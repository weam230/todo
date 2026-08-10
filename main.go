package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Todo struct {
	ID          int        `json:"id" gorm:"primaryKey;autoIncrement"`
	Title       string     `json:"title" gorm:"type:varchar(255);not null"`
	Completed   bool       `json:"completed" gorm:"not null"`
	Category    string     `json:"category" gorm:"type:varchar(50);not null"`
	Priority    string     `json:"priority" gorm:"type:varchar(10);not null"`
	CompletedAt *time.Time `json:"completedAt" gorm:"type:timestamp"`
	DueDate     *time.Time `json:"dueDate" gorm:"type:timestamp"`
}

type TodoInput struct {
	Title     string  `json:"title"`
	Completed bool    `json:"completed"`
	Category  string  `json:"category"`
	Priority  string  `json:"priority"`
	DueDate   *string `json:"dueDate"`
}

type CategoryUpdateInput struct {
	Completed bool `json:"completed"`
}

var db *gorm.DB

var validPriorities = map[string]bool{
	"Low":    true,
	"Medium": true,
	"High":   true,
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, relying on system environment variables")
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"),
	)

	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect to database:", err)
	}

	db = database
	db.AutoMigrate(&Todo{})

	fmt.Println("✅ Connected to database successfully")

	router := gin.Default()

	router.GET("/todos", getTodos)
	router.GET("/todos/search", searchTodos)
	router.GET("/todos/category/:category", getTodosByCategory)
	router.GET("/todos/status/:status", getTodosByStatus)
	router.GET("/todos/:id", getTodoByID)

	router.POST("/todos", createTodo)

	router.PUT("/todos/category/:category", updateCategoryStatus)
	router.PUT("/todos/:id", updateTodo)

	router.DELETE("/todos/:id", deleteTodo)
	router.DELETE("/todos", deleteAllTodos)

	router.Run(":8080")
}

func validateInput(input TodoInput) (*time.Time, error) {
	if strings.TrimSpace(input.Title) == "" {
		return nil, fmt.Errorf("title cannot be empty")
	}

	if !validPriorities[input.Priority] {
		return nil, fmt.Errorf("priority must be Low, Medium, or High")
	}

	var dueDate *time.Time
	if input.DueDate != nil && strings.TrimSpace(*input.DueDate) != "" {
		parsed, err := time.Parse(time.RFC3339, *input.DueDate)
		if err != nil {
			return nil, fmt.Errorf("dueDate must be a valid ISO 8601 date")
		}
		parsedUTC := parsed.UTC()

		if parsedUTC.Before(time.Now().UTC()) {
			return nil, fmt.Errorf("dueDate cannot be in the past")
		}
		dueDate = &parsedUTC
	}

	return dueDate, nil
}

func getTodos(c *gin.Context) {
	var todos []Todo
	if result := db.Find(&todos); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	c.JSON(http.StatusOK, todos)
}

// GET /todos/:id
func getTodoByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var todo Todo
	if result := db.First(&todo, id); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
		return
	}

	c.JSON(http.StatusOK, todo)
}

// GET /todos/category/:category
func getTodosByCategory(c *gin.Context) {
	category := c.Param("category")

	var todos []Todo
	if result := db.Where("category = ?", category).Find(&todos); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	c.JSON(http.StatusOK, todos)
}

func getTodosByStatus(c *gin.Context) {
	statusParam := c.Param("status")
	status, err := strconv.ParseBool(statusParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "status must be true or false"})
		return
	}

	var todos []Todo
	if result := db.Where("completed = ?", status).Find(&todos); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	c.JSON(http.StatusOK, todos)
}

func searchTodos(c *gin.Context) {
	query := c.Query("q")

	var todos []Todo
	if result := db.Where("title ILIKE ?", "%"+query+"%").Find(&todos); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	c.JSON(http.StatusOK, todos)
}

// POST /todos
func createTodo(c *gin.Context) {
	var input TodoInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
		return
	}

	dueDate, err := validateInput(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var completedAt *time.Time
	if input.Completed {
		now := time.Now().UTC()
		completedAt = &now
	}

	todo := Todo{
		Title:       input.Title,
		Completed:   input.Completed,
		Category:    input.Category,
		Priority:    input.Priority,
		DueDate:     dueDate,
		CompletedAt: completedAt,
	}

	if result := db.Create(&todo); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	c.JSON(http.StatusOK, todo)
}

func updateTodo(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var todo Todo
	if result := db.First(&todo, id); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
		return
	}

	var input TodoInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
		return
	}

	dueDate, err := validateInput(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	todo.Title = input.Title
	todo.Category = input.Category
	todo.Priority = input.Priority
	todo.DueDate = dueDate
	todo.Completed = input.Completed

	if input.Completed {
		now := time.Now().UTC()
		todo.CompletedAt = &now
	} else {
		todo.CompletedAt = nil
	}

	if result := db.Save(&todo); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	c.JSON(http.StatusOK, todo)
}

func updateCategoryStatus(c *gin.Context) {
	category := c.Param("category")

	var input CategoryUpdateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
		return
	}

	updates := map[string]interface{}{
		"completed": input.Completed,
	}

	if input.Completed {
		now := time.Now().UTC()
		updates["completed_at"] = &now
	} else {
		updates["completed_at"] = nil
	}

	if result := db.Model(&Todo{}).Where("category = ?", category).Updates(updates); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "category updated"})
}

func deleteTodo(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var todo Todo
	if result := db.First(&todo, id); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
		return
	}

	if result := db.Delete(&todo); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Todo deleted"})
}

func deleteAllTodos(c *gin.Context) {
	if result := db.Where("1 = 1").Delete(&Todo{}); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "all todos deleted"})
}
