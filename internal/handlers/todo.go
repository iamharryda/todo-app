package handlers

import (
	"net/http"
	"strconv"
	"todo-app/internal/database"
	"todo-app/internal/models"

	"github.com/gin-gonic/gin"
)

// GetTodos - GET /api/todos (User sees own todos, Admin sees all)
func GetTodos(c *gin.Context) {
	userID, _ := c.Get("user_id")
	role, _ := c.Get("role")

	var todos []models.Todo
	query := database.DB

	// Admins can see all todos, users only see their own
	if role.(models.Role) != models.RoleAdmin {
		query = query.Where("user_id = ?", userID)
	}

	// Optional filters
	if completed := c.Query("completed"); completed != "" {
		query = query.Where("completed = ?", completed == "true")
	}

	if priority := c.Query("priority"); priority != "" {
		query = query.Where("priority = ?", priority)
	}

	// Sorting
	sortBy := c.DefaultQuery("sort", "created_at")
	order := c.DefaultQuery("order", "desc")
	query = query.Order(sortBy + " " + order)

	// Pagination
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if limit > 100 {
		limit = 100 // Max limit
	}
	offset := (page - 1) * limit

	var total int64
	query.Model(&models.Todo{}).Count(&total)

	if err := query.Limit(limit).Offset(offset).Find(&todos).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "Failed to fetch todos",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, models.PaginationResponse{
		Data:       todos,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: int((total + int64(limit) - 1) / int64(limit)),
	})
}

// GetTodo - GET /api/todos/:id
func GetTodo(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("user_id")
	role, _ := c.Get("role")

	var todo models.Todo
	if err := database.DB.First(&todo, id).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error: "Todo not found",
			Code:  http.StatusNotFound,
		})
		return
	}

	// Users can only see their own todos
	if role.(models.Role) != models.RoleAdmin && todo.UserId != userID {
		c.JSON(http.StatusForbidden, models.ErrorResponse{
			Error: "Access denied",
			Code:  http.StatusForbidden,
		})
		return
	}

	c.JSON(http.StatusOK, todo)
}

// CreateTodo - POST /api/todos
func CreateTodo(c *gin.Context) {
	var req models.CreatedTodoRequest
	UserID, _ := c.Get("user_id")

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid request body",
			Code:    http.StatusBadRequest,
			Details: err.Error(),
		})
		return
	}

	// Default priority
	priority := req.Priority
	if priority == 0 {
		priority = 1
	}

	todo := models.Todo{
		Title:       req.Title,
		Description: req.Description,
		Priority:    priority,
		DueDate:     req.DueDate,
		UserId:      int(UserID.(uint)),
	}

	if err := database.DB.Create(&todo).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "Failed to create todo",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusCreated, todo)
}

// UpdateTodo - PUT /api/todos/:id
func UpdateTodo(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("user_id")
	role, _ := c.Get("role")

	var todo models.Todo
	if err := database.DB.First(&todo, id).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error: "Todo not found",
			Code:  http.StatusNotFound,
		})
		return
	}

	// Users can only update their own todos
	if role.(models.Role) != models.RoleAdmin && todo.UserId != userID {
		c.JSON(http.StatusForbidden, models.ErrorResponse{
			Error: "Access denied",
			Code:  http.StatusForbidden,
		})
		return
	}

	var req models.UpdateTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid request body",
			Code:    http.StatusBadRequest,
			Details: err.Error(),
		})
		return
	}

	// Update only provided fields
	updates := make(map[string]interface{})
	if req.Title != nil {
		updates["title"] = *req.Title
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.Completed != nil {
		updates["completed"] = *req.Completed
	}
	if req.Priority != nil {
		updates["priority"] = *req.Priority
	}
	if req.DueDate != nil {
		updates["due_date"] = req.DueDate
	}

	if err := database.DB.Model(&todo).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "Failed to update todo",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	// Reload
	database.DB.First(&todo, id)

	c.JSON(http.StatusOK, todo)
}

// DeleteTodo - DELETE /api/todos/:id
func DeleteTodo(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("user_id")
	role, _ := c.Get("role")

	var todo models.Todo
	if err := database.DB.First(&todo, id).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error: "Todo not found",
			Code:  http.StatusNotFound,
		})
		return
	}

	// Users can only delete their own todos
	if role.(models.Role) != models.RoleAdmin && todo.UserId != userID {
		c.JSON(http.StatusForbidden, models.ErrorResponse{
			Error: "Access denied",
			Code:  http.StatusForbidden,
		})
		return
	}

	if err := database.DB.Delete(&todo).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "Failed to delete todo",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse{
		Message: "Todo deleted successfully",
	})
}

// ==================== ADMIN ONLY HANDLERS ====================

// GetAllUsers - GET /admin/users (Admin only)
func GetAllUsers(c *gin.Context) {
	var users []models.User
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset := (page - 1) * limit

	var total int64
	database.DB.Model(&models.User{}).Count(&total)

	if err := database.DB.Limit(limit).Offset(offset).Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "Failed to fetch users",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, models.PaginationResponse{
		Data:       users,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: int((total + int64(limit) - 1) / int64(limit)),
	})
}

// ToggleUserStatus - PATCH /admin/users/:id/status (Admin only)
func ToggleUserStatus(c *gin.Context) {
	id := c.Param("id")

	var user models.User
	if err := database.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error: "User not found",
			Code:  http.StatusNotFound,
		})
		return
	}

	// Toggle active status
	newStatus := !user.IsActive
	if err := database.DB.Model(&user).Update("is_active", newStatus).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "Failed to update user status",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	message := "User activated successfully"
	if !newStatus {
		message = "User deactivated successfully"
	}

	c.JSON(http.StatusOK, models.SuccessResponse{
		Message: message,
		Data:    gin.H{"is_active": newStatus},
	})
}

// PromoteToAdmin - PATCH /admin/users/:id/promote (Admin only)
func PromoteToAdmin(c *gin.Context) {
	id := c.Param("id")
	currentUserID, _ := c.Get("user_id")

	var user models.User
	if err := database.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error: "User not found",
			Code:  http.StatusNotFound,
		})
		return
	}

	// Prevent self-promotion (already admin)
	if user.ID == currentUserID {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "Cannot change your own role",
			Code:  http.StatusBadRequest,
		})
		return
	}

	newRole := models.RoleAdmin
	if user.Role == models.RoleAdmin {
		newRole = models.RoleUser // Demote if already admin
	}

	if err := database.DB.Model(&user).Update("role", newRole).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "Failed to update user role",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponse{
		Message: "User role updated successfully",
		Data:    gin.H{"role": newRole},
	})
}
