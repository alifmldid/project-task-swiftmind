package models

import "time"

type User struct {
	ID        string    `gorm:"type:uuid;primaryKey" json:"id"`
	Name      string    `gorm:"size:200;not null"     json:"name"`
	Email     string    `gorm:"size:255;unique;not null" json:"email"`
	Role      string    `gorm:"type:VARCHAR(20);not null" json:"role"` // admin|manager|developer
	CreatedAt time.Time `json:"created_at"`
}
