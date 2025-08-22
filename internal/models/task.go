package models

import "time"

type Task struct {
	ID          string     `gorm:"type:uuid;primaryKey" json:"id"`
	ProjectID   string     `gorm:"type:uuid;not null"   json:"project_id"`
	Project     Project    `gorm:"foreignKey:ProjectID" json:"-"`
	Name        string     `gorm:"size:255;not null"    json:"name"`
	Description string     `gorm:"type:text;not null"   json:"description"`
	Status      string     `gorm:"type:VARCHAR(20);not null" json:"status"`   // todo|in_progress|completed
	Priority    string     `gorm:"type:VARCHAR(20);not null" json:"priority"` // low|medium|high|critical
	AssigneeID  string     `gorm:"type:uuid;not null"   json:"assignee_id"`
	Assignee    User       `gorm:"foreignKey:AssigneeID" json:"assignee"`
	DueDate     *time.Time `json:"due_date"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}
