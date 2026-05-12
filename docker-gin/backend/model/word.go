package model

import "time"

type Word struct {
	ID         uint       `gorm:"primaryKey" json:"id"`
	UserID     uint       `gorm:"index;not null" json:"user_id"`
	Word       string     `gorm:"not null;size:255" json:"word"`
	Meaning    string     `gorm:"not null;type:text" json:"meaning"`
	Examples   string     `gorm:"not null;type:json" json:"examples"`
	AIProvider string     `gorm:"column:ai_provider;not null;size:50" json:"ai_provider"`
	CreatedAt  time.Time  `json:"created_at"`
	DeletedAt  *time.Time `gorm:"index" json:"deleted_at"`
}

func (Word) TableName() string {
	return "words"
}
