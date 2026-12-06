package internal

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"smart-home/model"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/jwt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	fcmQueueSize   = 100
	fcmBatchWindow = 2 * time.Second // messages arriving within this window are sent as one push
	fcmMaxLength   = 3000            // data payload limit is 4 KB
	fcmScope       = "https://www.googleapis.com/auth/firebase.messaging"
	fcmTTL         = "86400s" // a phone that is off longer than a day gets nothing (the history has it)
)

// ErrFcmTokenGone means FCM no longer knows the token (app uninstalled, token rotated); it was removed.
var ErrFcmTokenGone = errors.New("push token is no longer valid")

// FcmNotifier sends notifications to the registered app installs via the FCM HTTP v1 API,
// authenticated with a Firebase service account key.
type FcmNotifier struct {
	db        *gorm.DB
	projectID string
	client    *http.Client // adds the OAuth token
	queue     chan string
}

type serviceAccountKey struct {
	ProjectID   string `json:"project_id"`
	ClientEmail string `json:"client_email"`
	PrivateKey  string `json:"private_key"`
	TokenURI    string `json:"token_uri"`
}

// NewFcmNotifier reads the service account key file; with no file push notifications are disabled.
func NewFcmNotifier(db *gorm.DB, credentialsFile string) (*FcmNotifier, error) {
	f := &FcmNotifier{db: db, queue: make(chan string, fcmQueueSize)}
	if credentialsFile == "" {
		slog.Warn("[fcm] FCM_CREDENTIALS_FILE not set, push notifications are disabled")
		return f, nil
	}
	data, err := os.ReadFile(credentialsFile)
	if err != nil {
		return nil, fmt.Errorf("FCM_CREDENTIALS_FILE: %w", err)
	}
	var key serviceAccountKey
	if err := json.Unmarshal(data, &key); err != nil {
		return nil, fmt.Errorf("FCM_CREDENTIALS_FILE: %w", err)
	}
	if key.ProjectID == "" || key.ClientEmail == "" || key.PrivateKey == "" {
		return nil, errors.New("FCM_CREDENTIALS_FILE: not a service account key (project_id, client_email, private_key)")
	}
	if key.TokenURI == "" {
		key.TokenURI = "https://oauth2.googleapis.com/token"
	}
	conf := &jwt.Config{
		Email:      key.ClientEmail,
		PrivateKey: []byte(key.PrivateKey),
		TokenURL:   key.TokenURI,
		Scopes:     []string{fcmScope},
	}
	ctx := context.WithValue(context.Background(), oauth2.HTTPClient, &http.Client{Timeout: 10 * time.Second})
	f.client = oauth2.NewClient(ctx, conf.TokenSource(ctx))
	f.client.Timeout = 10 * time.Second
	f.projectID = key.ProjectID
	return f, nil
}

func (f *FcmNotifier) Enabled() bool {
	return f.client != nil
}

// Register stores (or refreshes) an app install's token.
func (f *FcmNotifier) Register(token, name string) error {
	row := model.PushToken{Token: token, Name: name}
	return f.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "token"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "updated_at"}),
	}).Create(&row).Error
}

func (f *FcmNotifier) Unregister(token string) error {
	return f.db.Where("token = ?", token).Delete(&model.PushToken{}).Error
}

// Notify queues a message for every registered install; it never blocks.
func (f *FcmNotifier) Notify(text string) {
	if !f.Enabled() {
		return
	}
	select {
	case f.queue <- text:
	default:
		slog.Warn("[fcm] queue full, dropping message", "text", text)
	}
}

// SendTo delivers a message to one token synchronously (test button).
func (f *FcmNotifier) SendTo(token, text string) error {
	if !f.Enabled() {
		return errors.New("push notifications are not configured")
	}
	return f.send(token, text)
}

// Run delivers queued messages, merging bursts into one push like the Telegram notifier.
func (f *FcmNotifier) Run() chan struct{} {
	quit := make(chan struct{})
	go func() {
		for {
			select {
			case first := <-f.queue:
				batch := []string{first}
				timer := time.NewTimer(fcmBatchWindow)
			collect:
				for {
					select {
					case text := <-f.queue:
						batch = append(batch, text)
					case <-timer.C:
						break collect
					case <-quit:
						timer.Stop()
						break collect
					}
				}
				f.broadcast(chunkLines(batch, fcmMaxLength))
			case <-quit:
				return
			}
		}
	}()
	return quit
}

func (f *FcmNotifier) broadcast(chunks []string) {
	var tokens []model.PushToken
	if err := f.db.Find(&tokens).Error; err != nil {
		slog.Error("[fcm] token list error", "err", err)
		return
	}
	for _, t := range tokens {
		for _, text := range chunks {
			if err := f.send(t.Token, text); err != nil {
				slog.Warn("[fcm] send error", "install", t.Name, "err", err)
				if errors.Is(err, ErrFcmTokenGone) {
					break
				}
			}
		}
	}
}

type fcmMessage struct {
	Message struct {
		Token   string            `json:"token"`
		Data    map[string]string `json:"data"`
		Android struct {
			Priority string `json:"priority"`
			TTL      string `json:"ttl"`
		} `json:"android"`
	} `json:"message"`
}

type fcmError struct {
	Error struct {
		Status  string `json:"status"`
		Message string `json:"message"`
		Details []struct {
			ErrorCode string `json:"errorCode"`
		} `json:"details"`
	} `json:"error"`
}

// send posts a data-only message: the app builds the notification itself, so it can
// honour its on/off setting and open the history on tap.
func (f *FcmNotifier) send(token, text string) error {
	var msg fcmMessage
	msg.Message.Token = token
	msg.Message.Data = map[string]string{"body": text}
	msg.Message.Android.Priority = "HIGH"
	msg.Message.Android.TTL = fcmTTL
	body, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	url := fmt.Sprintf("https://fcm.googleapis.com/v1/projects/%s/messages:send", f.projectID)
	resp, err := f.client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		return nil
	}
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	var e fcmError
	_ = json.Unmarshal(raw, &e)
	gone := resp.StatusCode == http.StatusNotFound
	for _, d := range e.Error.Details {
		if d.ErrorCode == "UNREGISTERED" {
			gone = true
		}
	}
	if gone {
		if err := f.Unregister(token); err != nil {
			slog.Error("[fcm] token delete error", "err", err)
		}
		return ErrFcmTokenGone
	}
	return fmt.Errorf("FCM returned %d %s: %s", resp.StatusCode, e.Error.Status, strings.TrimSpace(e.Error.Message))
}
