package web

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"smart-home/internal"
	"strconv"
	"strings"
	"time"
)

const (
	historyPageDefault = 50
	historyPageMax     = 200
)

// PushController manages the app installs that get push notifications, and the notification history.
type PushController struct {
	fcm     *internal.FcmNotifier
	history *internal.NotificationHistory
}

func NewPushController(fcm *internal.FcmNotifier, history *internal.NotificationHistory) *PushController {
	return &PushController{fcm: fcm, history: history}
}

type PushTokenRequest struct {
	Token string `json:"token"`
	Name  string `json:"name,omitempty"`
}

func decodePushToken(w http.ResponseWriter, r *http.Request) (*PushTokenRequest, bool) {
	var req PushTokenRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req); err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return nil, false
	}
	req.Token = strings.TrimSpace(req.Token)
	req.Name = strings.TrimSpace(req.Name)
	if req.Token == "" || len(req.Token) > 4096 {
		http.Error(w, "token is required", http.StatusBadRequest)
		return nil, false
	}
	if len(req.Name) > 128 {
		req.Name = req.Name[:128]
	}
	return &req, true
}

// Register: POST /api/push/register {token, name}; 503 when the backend has no FCM credentials.
func (c *PushController) Register(w http.ResponseWriter, r *http.Request) {
	req, ok := decodePushToken(w, r)
	if !ok {
		return
	}
	if !c.fcm.Enabled() {
		http.Error(w, "set FCM_CREDENTIALS_FILE", http.StatusServiceUnavailable)
		return
	}
	if err := c.fcm.Register(req.Token, req.Name); err != nil {
		slog.Error("[push][register] error", "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	slog.Info("[push][register] success", "install", req.Name)
	w.WriteHeader(http.StatusNoContent)
}

// Unregister: POST /api/push/unregister {token}.
func (c *PushController) Unregister(w http.ResponseWriter, r *http.Request) {
	req, ok := decodePushToken(w, r)
	if !ok {
		return
	}
	if err := c.fcm.Unregister(req.Token); err != nil {
		slog.Error("[push][unregister] error", "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Test: POST /api/push/test {token} sends a push to that install right away.
func (c *PushController) Test(w http.ResponseWriter, r *http.Request) {
	req, ok := decodePushToken(w, r)
	if !ok {
		return
	}
	if !c.fcm.Enabled() {
		http.Error(w, "set FCM_CREDENTIALS_FILE", http.StatusServiceUnavailable)
		return
	}
	if err := c.fcm.SendTo(req.Token, "🔔 Smart home: test notification"); err != nil {
		slog.Warn("[push][test] failed", "err", err)
		status := http.StatusBadGateway
		if errors.Is(err, internal.ErrFcmTokenGone) {
			status = http.StatusGone
		}
		http.Error(w, err.Error(), status)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type NotificationLogResponse struct {
	ID   uint      `json:"id"`
	Time time.Time `json:"time"`
	Text string    `json:"text"`
}

// History: GET /api/notifications/history?before=<id>&limit=<n> — newest first; page on with
// before = the last id received. Kept for internal.NotificationHistoryRetention.
func (c *PushController) History(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var before uint64
	if s := q.Get("before"); s != "" {
		var err error
		if before, err = strconv.ParseUint(s, 10, 32); err != nil {
			http.Error(w, "bad before", http.StatusBadRequest)
			return
		}
	}
	limit := historyPageDefault
	if s := q.Get("limit"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 {
			http.Error(w, "bad limit", http.StatusBadRequest)
			return
		}
		limit = min(n, historyPageMax)
	}
	rows, err := c.history.Page(uint(before), limit)
	if err != nil {
		slog.Error("[notify-history] read error", "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	out := make([]NotificationLogResponse, len(rows))
	for i, row := range rows {
		out[i] = NotificationLogResponse{ID: row.ID, Time: row.CreatedAt.UTC(), Text: row.Text}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}
