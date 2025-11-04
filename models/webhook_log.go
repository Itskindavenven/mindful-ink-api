package models

import "time"

type WebhookLog struct {
	ID         uint      `gorm:"primaryKey"`
	EventType  string    `json:"event_type"`
	ResourceID string    `json:"resource_id"`
	Status     string    `json:"status"`
	RawBody    string    `json:"raw_body" gorm:"type:text"`
	CreatedAt  time.Time `json:"created_at"`
}
