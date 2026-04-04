package model

import (
	"time"

	"gorm.io/gorm"
)

type ContactStatus int

const (
	StatusPending ContactStatus = iota // 0
	StatusReplied                      // 1
	StatusClosed                       // 2
)

type Contact struct {
	ID             string         `gorm:"primaryKey;size:26" json:"id"`
	Name           string         `gorm:"size:255;not null" json:"name"`
	Email          string         `gorm:"size:255;not null" json:"email"`
	WhatsappNumber string         `gorm:"size:25;not null" json:"whatsapp_number"`
	Subject        string         `gorm:"size:255;not null" json:"subject"`
	Message        string         `gorm:"type:text;not null" json:"message"`
	Status         ContactStatus  `gorm:"default:0" json:"status"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}
