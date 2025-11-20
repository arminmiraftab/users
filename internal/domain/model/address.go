package model

import "time"

type Address struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `json:"user_id" gorm:"index"`
	Address   string    `json:"address"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
type InputAddress struct {
	ID      uint   `json:"id"`
	UserID  uint   `json:"user_id"`
	Address string `json:"address"`
}
