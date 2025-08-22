package models

import "time"

type Project struct {
	ID          string    `gorm:"type:uuid;primaryKey" json:"id"`
	Name        string    `gorm:"size:255;not null"    json:"name"`
	Description string    `gorm:"type:text;not null"   json:"description"`
	Status      string    `gorm:"type:VARCHAR(20);not null" json:"status"` // active|completed|archived
	OwnerID     string    `gorm:"type:uuid;not null"   json:"owner_id"`
	Owner       User      `gorm:"foreignKey:OwnerID"   json:"owner"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Tasks       []Task    `gorm:"foreignKey:ProjectID" json:"-"`
}
