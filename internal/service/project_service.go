package service

import (
	"context"
	"time"

	"projects/internal/cache"
	"projects/internal/models"
	"projects/internal/repository"
)

type ProjectService struct {
	repo  repository.ProjectRepository
	cache *cache.RedisCache
}

func NewProjectService(r repository.ProjectRepository, c *cache.RedisCache) *ProjectService {
	return &ProjectService{repo: r, cache: c}
}

func cacheKey(projectID string) string { return "project:detail:" + projectID }

func (s *ProjectService) GetProjectDetail(ctx context.Context, projectID string) (models.ProjectDetailResponse, error) {
	// 1) Try cache
	var cached models.ProjectDetailResponse
	if ok, _ := s.cache.Get(ctx, cacheKey(projectID), &cached); ok {
		return cached, nil
	}

	// 2) DB fallback
	p, tasks, err := s.repo.GetProjectWithTasks(projectID)
	if err != nil {
		return models.ProjectDetailResponse{}, err
	}
	completed, inProg, todo, total, _ := s.repo.GetTaskSummary(projectID)

	// 3) Compose DTO
	resp := models.ProjectDetailResponse{
		Project: models.ProjectDTO{
			ID:          p.ID,
			Name:        p.Name,
			Description: p.Description,
			Status:      p.Status,
			CreatedAt:   p.CreatedAt.UTC().Format(time.RFC3339),
			Owner:       models.OwnerDTO{ID: p.Owner.ID, Name: p.Owner.Name, Email: p.Owner.Email},
		},
		Summary: models.SummaryDTO{
			TotalTasks:      int(total),
			CompletedTasks:  int(completed),
			InProgressTasks: int(inProg),
			TodoTasks:       int(todo),
			OverallProgress: func() float64 {
				if total == 0 {
					return 0
				}
				return float64(completed) * 100.0 / float64(total)
			}(),
		},
	}
	for _, t := range tasks {
		resp.Tasks = append(resp.Tasks, models.TaskDTO{
			ID:                 t.ID,
			Name:               t.Name,
			Status:             t.Status,
			Priority:           t.Priority,
			Assignee:           models.AssigneeDTO{ID: t.Assignee.ID, Name: t.Assignee.Name},
			SubtaskCount:       0,
			CompletedSubtasks:  0,
			ProgressPercentage: 0.0,
		})
	}

	// 4) Set cache (TTL 5m)
	_ = s.cache.Set(ctx, cacheKey(projectID), resp)
	return resp, nil
}

func (s *ProjectService) InvalidateProject(projectID string) {
	_ = s.cache.Delete(context.Background(), cacheKey(projectID))
}
