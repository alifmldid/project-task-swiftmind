package handler

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"projects/internal/models"
	"projects/internal/repository"
	"projects/internal/service"
	"projects/internal/utils"

	"github.com/gin-gonic/gin"
)

type ProjectHandler struct {
	svc  *service.ProjectService
	repo repository.ProjectRepository
}

func NewProjectHandler(svc *service.ProjectService, repo repository.ProjectRepository) *ProjectHandler {
	return &ProjectHandler{svc: svc, repo: repo}
}

// GET /api/projects/:project_id
func (h *ProjectHandler) GetProjectDetail(c *gin.Context) {
	id := c.Param("project_id")
	resp, err := h.svc.GetProjectDetail(c.Request.Context(), id)
	if err != nil {
		utils.JSON(c, http.StatusNotFound, utils.NewError("PROJECT_NOT_FOUND",
			"Project with id '"+id+"' not found",
			map[string]any{"project_id": id}))
		return
	}
	utils.JSON(c, http.StatusOK, resp)
}

// GET /api/projects
func (h *ProjectHandler) ListProjects(c *gin.Context) {
	status := c.DefaultQuery("status", "active")
	owner := c.Query("owner_id")
	search := c.Query("search")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	sortBy := c.DefaultQuery("sort_by", "created_at")
	sortOrder := strings.ToLower(c.DefaultQuery("sort_order", "desc"))

	// validation 422
	allowedStatus := map[string]struct{}{"active": {}, "completed": {}, "archived": {}}
	if _, ok := allowedStatus[status]; !ok {
		utils.JSON(c, http.StatusUnprocessableEntity,
			utils.NewError("VALIDATION_ERROR", "invalid status", map[string]any{"status": status}))
		return
	}
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if sortBy != "name" && sortBy != "created_at" && sortBy != "status" {
		sortBy = "created_at"
	}
	if sortOrder != "asc" && sortOrder != "desc" {
		sortOrder = "desc"
	}

	f := repository.StatusFilter{
		Status: status, OwnerID: owner, Search: search,
		Page: page, Limit: limit, SortBy: sortBy, SortOrder: sortOrder,
	}
	list, total, err := h.repo.ListProjects(f)
	if err != nil {
		utils.JSON(c, http.StatusInternalServerError, utils.NewError("SERVER_ERROR", "database error", nil))
		return
	}

	// map to DTO
	items := make([]models.ProjectListItemDTO, 0, len(list))
	for _, p := range list {
		completed, inProg, _, totalTasks, _ := h.repo.GetTaskSummary(p.ID)
		items = append(items, models.ProjectListItemDTO{
			ID:     p.ID,
			Name:   p.Name,
			Status: p.Status,
			Owner:  models.OwnerDTO{ID: p.Owner.ID, Name: p.Owner.Name},
			TaskSummary: models.TaskSummaryDTO{
				Total: int(totalTasks), Completed: int(completed), InProgress: int(inProg),
			},
			CreatedAt: p.CreatedAt.UTC().Format(time.RFC3339),
		})
	}

	totalPages := (int(total) + limit - 1) / limit
	resp := models.ProjectListResponse{
		Data: items,
		Pagination: models.PaginationDTO{
			Page: page, Limit: limit,
			TotalItems: int(total), TotalPages: totalPages,
			HasNext: page < totalPages, HasPrevious: page > 1,
		},
	}
	utils.JSON(c, http.StatusOK, resp)
}
