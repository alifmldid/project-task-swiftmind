package models

type OwnerDTO struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email,omitempty"`
}

type AssigneeDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type TaskDTO struct {
	ID                 string      `json:"id"`
	Name               string      `json:"name"`
	Status             string      `json:"status"`
	Priority           string      `json:"priority"`
	Assignee           AssigneeDTO `json:"assignee"`
	SubtaskCount       int         `json:"subtask_count"`
	CompletedSubtasks  int         `json:"completed_subtasks"`
	ProgressPercentage float64     `json:"progress_percentage"`
}

type ProjectDTO struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Status      string   `json:"status"`
	CreatedAt   string   `json:"created_at"`
	Owner       OwnerDTO `json:"owner"`
}

type SummaryDTO struct {
	TotalTasks      int     `json:"total_tasks"`
	CompletedTasks  int     `json:"completed_tasks"`
	InProgressTasks int     `json:"in_progress_tasks"`
	TodoTasks       int     `json:"todo_tasks"`
	OverallProgress float64 `json:"overall_progress"`
}

type ProjectDetailResponse struct {
	Project ProjectDTO `json:"project"`
	Tasks   []TaskDTO  `json:"tasks"`
	Summary SummaryDTO `json:"summary"`
}

type TaskSummaryDTO struct {
	Total      int `json:"total"`
	Completed  int `json:"completed"`
	InProgress int `json:"in_progress"`
}

type ProjectListItemDTO struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Status      string         `json:"status"`
	Owner       OwnerDTO       `json:"owner"`
	TaskSummary TaskSummaryDTO `json:"task_summary"`
	CreatedAt   string         `json:"created_at"`
}

type PaginationDTO struct {
	Page        int  `json:"page"`
	Limit       int  `json:"limit"`
	TotalItems  int  `json:"total_items"`
	TotalPages  int  `json:"total_pages"`
	HasNext     bool `json:"has_next"`
	HasPrevious bool `json:"has_previous"`
}

type ProjectListResponse struct {
	Data       []ProjectListItemDTO `json:"data"`
	Pagination PaginationDTO        `json:"pagination"`
}
