package internal

import (
	"log/slog"
	"smart-home/model"
	"time"

	"gorm.io/gorm"
)

// NotificationHistoryRetention is how long sent notifications stay in the history.
const NotificationHistoryRetention = 30 * 24 * time.Hour

// NotificationHistory keeps every sent notification (a Messenger) for the clients' history list.
type NotificationHistory struct {
	db *gorm.DB
}

func NewNotificationHistory(db *gorm.DB) *NotificationHistory {
	return &NotificationHistory{db: db}
}

// Notify stores the message and drops entries past the retention.
func (h *NotificationHistory) Notify(text string) {
	now := time.Now().UTC()
	if err := h.db.Create(&model.NotificationLog{CreatedAt: now, Text: text}).Error; err != nil {
		slog.Error("[notify-history] store error", "err", err)
		return
	}
	if err := h.db.Where("created_at < ?", now.Add(-NotificationHistoryRetention)).Delete(&model.NotificationLog{}).Error; err != nil {
		slog.Warn("[notify-history] prune error", "err", err)
	}
}

// Page returns up to limit entries, newest first, older than the entry beforeId (0 = from the newest).
func (h *NotificationHistory) Page(beforeId uint, limit int) ([]model.NotificationLog, error) {
	var rows []model.NotificationLog
	q := h.db.Order("id DESC").Limit(limit)
	if beforeId > 0 {
		q = q.Where("id < ?", beforeId)
	}
	err := q.Find(&rows).Error
	return rows, err
}
