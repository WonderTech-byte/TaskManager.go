package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"gotask/db"
	"gotask/models"
)


func GetTasks(c *gin.Context) {
	user := currentUser(c)
	status := models.Status(c.Query("status"))
	if status != "" && !status.IsValid() {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"error": "invalid status, use one of: " + strings.Join(models.AllowedStatuses(), ", "),
		})
		return
	}

	page, limit, ok := parsePagination(c)
	if !ok {
		return
	}

	var tasks []models.Task
	query := db.DB.Where("user_id = ?", user.ID).Order("created_at desc")
	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Offset((page - 1) * limit).Limit(limit).Find(&tasks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not fetch tasks"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": tasks,
		"meta": gin.H{
			"page":  page,
			"limit": limit,
		},
	})
}


func CreateTask(c *gin.Context) {
	user := currentUser(c)

	var input models.CreateTaskInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	title := strings.TrimSpace(input.Title)
	if title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title cannot be empty"})
		return
	}

	task := models.Task{
		Title:       title,
		Description: input.Description,
		Status:      models.StatusPending,
		DueDate:     input.DueDate,
		UserID:      user.ID,
	}

	if err := db.DB.Create(&task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create task"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": task})
}


func GetTask(c *gin.Context) {
	user := currentUser(c)

	taskID, ok := parseTaskID(c)
	if !ok {
		return
	}

	task, ok := loadAuthorizedTask(c, taskID, user)
	if !ok {
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": task})
}

func UpdateTask(c *gin.Context) {
	user := currentUser(c)

	taskID, ok := parseTaskID(c)
	if !ok {
		return
	}

	task, ok := loadAuthorizedTask(c, taskID, user)
	if !ok {
		return
	}

	var input models.UpdateTaskInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	title := strings.TrimSpace(input.Title)
	if title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title cannot be empty"})
		return
	}
	if !input.Status.IsValid() {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"error": "invalid status, use one of: " + strings.Join(models.AllowedStatuses(), ", "),
		})
		return
	}

	task.Title = title
	task.Description = input.Description
	task.Status = input.Status
	task.DueDate = input.DueDate

	if err := db.DB.Save(task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update task"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": task})
}


func PatchTask(c *gin.Context) {
	user := currentUser(c)

	taskID, ok := parseTaskID(c)
	if !ok {
		return
	}

	task, ok := loadAuthorizedTask(c, taskID, user)
	if !ok {
		return
	}

	var payload map[string]json.RawMessage
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if len(payload) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request body cannot be empty"})
		return
	}

	updates := make(map[string]interface{})

	for field, raw := range payload {
		switch field {
		case "title":
			var title string
			if err := json.Unmarshal(raw, &title); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "title must be a string"})
				return
			}

			title = strings.TrimSpace(title)
			if title == "" {
				c.JSON(http.StatusBadRequest, gin.H{"error": "title cannot be empty"})
				return
			}

			updates["title"] = title
		case "description":
			var description string
			if err := json.Unmarshal(raw, &description); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "description must be a string"})
				return
			}

			updates["description"] = description
		case "status":
			var status models.Status
			if err := json.Unmarshal(raw, &status); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "status must be a string"})
				return
			}
			if !status.IsValid() {
				c.JSON(http.StatusUnprocessableEntity, gin.H{
					"error": "invalid status, use one of: " + strings.Join(models.AllowedStatuses(), ", "),
				})
				return
			}

			updates["status"] = status
		case "due_date":
			var dueDate *time.Time
			if err := json.Unmarshal(raw, &dueDate); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "due_date must be RFC3339 or null"})
				return
			}

			updates["due_date"] = dueDate
		default:
			c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported field: " + field})
			return
		}
	}

	if err := db.DB.Model(task).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not patch task"})
		return
	}

	if err := db.DB.First(task, task.ID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not reload task"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": task})
}


func DeleteTask(c *gin.Context) {
	user := currentUser(c)

	taskID, ok := parseTaskID(c)
	if !ok {
		return
	}

	task, ok := loadAuthorizedTask(c, taskID, user)
	if !ok {
		return
	}

	if err := db.DB.Delete(task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not delete task"})
		return
	}

	c.Status(http.StatusNoContent)
}

func currentUser(c *gin.Context) models.User {
	user, _ := c.MustGet("currentUser").(models.User)
	return user
}

func parseTaskID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return 0, false
	}

	return uint(id), true
}

func loadAuthorizedTask(c *gin.Context, taskID uint, user models.User) (*models.Task, bool) {
	var task models.Task
	if err := db.DB.First(&task, taskID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
			return nil, false
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not fetch task"})
		return nil, false
	}

	if task.UserID != user.ID {
		c.JSON(http.StatusForbidden, gin.H{"error": "not your task"})
		return nil, false
	}

	return &task, true
}

func parsePagination(c *gin.Context) (int, int, bool) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "page must be a positive integer"})
		return 0, 0, false
	}

	limit, err := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if err != nil || limit < 1 || limit > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be between 1 and 100"})
		return 0, 0, false
	}

	return page, limit, true
}
