package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"projects/internal/handler"
	"projects/internal/models"
	"projects/internal/repository"
	"projects/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&models.User{}, &models.Project{}, &models.Task{}); err != nil {
		t.Fatal(err)
	}
	// seed
	u1 := models.User{ID: "user-123", Name: "John Doe", Email: "john@company.com", Role: "manager", CreatedAt: time.Now()}
	u2 := models.User{ID: "user-789", Name: "Jane Smith", Email: "jane@company.com", Role: "developer", CreatedAt: time.Now()}
	p1 := models.Project{ID: "proj-123", Name: "E-commerce Platform", Description: "Online shopping application", Status: "active", OwnerID: u1.ID, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	t1 := models.Task{ID: "task-456", ProjectID: p1.ID, Name: "Setup Payment Gateway", Description: "", Status: "in_progress", Priority: "high", AssigneeID: u2.ID, CreatedAt: time.Now()}

	_ = db.Create(&u1).Error
	_ = db.Create(&u2).Error
	_ = db.Create(&p1).Error
	_ = db.Create(&t1).Error
	return db
}

type dummyCache struct{}                                                         // simple no-op cache
func (d *dummyCache) Get(ctx interface{}, k string, v interface{}) (bool, error) { return false, nil }
func (d *dummyCache) Set(ctx interface{}, k string, v interface{}) error         { return nil }
func (d *dummyCache) Delete(ctx interface{}, k string) error                     { return nil }

func TestGetProjectDetail_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)
	repo := repository.NewProjectRepository(db)
	// gunakan service tanpa redis (bypass). Kita bungkus kecil agar kompatibel:
	svc := service.NewProjectService(repo, nil) // cache nil -> tidak digunakan

	// hack kecil: service mengakses cache jika != nil; jadi safe dengan nil (pastikan code aman)
	h := handler.NewProjectHandler(svc, repo)

	r := gin.New()
	r.GET("/api/projects/:project_id", h.GetProjectDetail)

	req := httptest.NewRequest(http.MethodGet, "/api/projects/proj-123", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp models.ProjectDetailResponse
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	assert.Equal(t, "proj-123", resp.Project.ID)
	assert.Equal(t, "E-commerce Platform", resp.Project.Name)
	assert.Equal(t, 1, resp.Summary.InProgressTasks) // dari seed
}

func TestGetProjectDetail_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	_ = db.AutoMigrate(&models.User{}, &models.Project{}, &models.Task{})

	repo := repository.NewProjectRepository(db)
	svc := service.NewProjectService(repo, nil)
	h := handler.NewProjectHandler(svc, repo)

	r := gin.New()
	r.GET("/api/projects/:project_id", h.GetProjectDetail)

	req := httptest.NewRequest(http.MethodGet, "/api/projects/unknown", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}
