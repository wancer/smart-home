package model

import "time"

// PushToken is a Firebase Cloud Messaging registration token of an app install
// (the Android app registers it when notifications are enabled in its settings).
type PushToken struct {
	ID        uint   `gorm:"primaryKey"`
	Token     string `gorm:"size:4096;not null;uniqueIndex"`
	Name      string `gorm:"size:128"` // phone model, for logs only
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (PushToken) TableName() string { return "push_token" }

// NotificationLog is one notification as it was sent (Telegram / push), for the history in the clients.
type NotificationLog struct {
	ID        uint      `gorm:"primaryKey"`
	CreatedAt time.Time `gorm:"not null;index"`
	Text      string    `gorm:"not null"`
}

func (NotificationLog) TableName() string { return "notification_log" }
