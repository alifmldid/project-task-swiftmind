package repository

import (
	"errors"

	"projects/internal/models"

	"gorm.io/gorm"
)

type ProjectRepository interface {
	GetProjectWithTasks(projectID string) (models.Project, []models.Task, error)
	GetTaskSummary(projectID string) (completed, inProgress, todo, total int64, err error)
	ListProjects(filter StatusFilter) ([]models.Project, int64, error)
}

type StatusFilter struct {
	Status    string
	OwnerID   string
	Search    string
	Page      int
	Limit     int
	SortBy    string // name|created_at|status
	SortOrder string // asc|desc
}

type projectRepository struct{ db *gorm.DB }

func NewProjectRepository(db *gorm.DB) ProjectRepository {
	return &projectRepository{db: db}
}

func (r *projectRepository) GetProjectWithTasks(projectID string) (models.Project, []models.Task, error) {
	var p models.Project
	err := r.db.Preload("Owner").First(&p, "id = ?", projectID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.Project{}, nil, err
	}
	var tasks []models.Task
	if err2 := r.db.Preload("Assignee").
		Where("project_id = ?", projectID).
		Order("created_at ASC").
		Find(&tasks).Error; err2 != nil {
		return models.Project{}, nil, err2
	}
	return p, tasks, nil
}

func (r *projectRepository) GetTaskSummary(projectID string) (completed, inProgress, todo, total int64, err error) {
	type row struct {
		Status string
		Cnt    int64
	}
	var rows []row
	err = r.db.Model(&models.Task{}).
		Select("status, COUNT(*) as cnt").
		Where("project_id = ?", projectID).
		Group("status").Scan(&rows).Error
	for _, x := range rows {
		total += x.Cnt
		switch x.Status {
		case "completed":
			completed = x.Cnt
		case "in_progress":
			inProgress = x.Cnt
		case "todo":
			todo = x.Cnt
		}
	}
	return
}

func (r *projectRepository) ListProjects(f StatusFilter) ([]models.Project, int64, error) {
	q := r.db.Model(&models.Project{}).Preload("Owner")
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.OwnerID != "" {
		q = q.Where("owner_id = ?", f.OwnerID)
	}
	if f.Search != "" {
		like := "%" + f.Search + "%"
		q = q.Where("name ILIKE ? OR description ILIKE ?", like, like)
	}

	sortCol := map[string]string{"name": "name", "created_at": "created_at", "status": "status"}
	col := sortCol[f.SortBy]
	if col == "" {
		col = "created_at"
	}
	dir := "DESC"
	if f.SortOrder == "asc" {
		dir = "ASC"
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []models.Project
	if err := q.Order(col + " " + dir).
		Limit(f.Limit).Offset((f.Page - 1) * f.Limit).
		Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
