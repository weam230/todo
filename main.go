package main
 
import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
 
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)
 
type Todo struct {
	ID        uint   `json:"id" gorm:"primaryKey"`
	Title     string `json:"title" gorm:"not null"`
	Completed bool   `json:"completed" gorm:"default:false"`
}
 
type TodoInput struct {
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}
 
var db *gorm.DB
 
func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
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
 
	router := gin.Default()
 
	// GET /todos
	router.GET("/todos", func(c *gin.Context) {
		var todos []Todo
		db.Find(&todos)
		c.JSON(http.StatusOK, todos)
	})
 
	// GET /todos/:id
	router.GET("/todos/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
			return
		}
 
		var todo Todo
		result := db.First(&todo, id)
		if result.Error != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
			return
		}
 
		c.JSON(http.StatusOK, todo)
	})
 
	// POST /todos
	router.POST("/todos", func(c *gin.Context) {
		var input TodoInput
 
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
			return
		}
 
		if strings.TrimSpace(input.Title) == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Title cannot be empty"})
			return
		}
 
		todo := Todo{
			Title:     input.Title,
			Completed: input.Completed,
		}
 
		db.Create(&todo)
 
		c.JSON(http.StatusOK, todo)
	})
 
	// PUT /todos/:id
	router.PUT("/todos/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
			return
		}
 
		var input TodoInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
			return
		}
 
		if strings.TrimSpace(input.Title) == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Title cannot be empty"})
			return
		}
 
		var todo Todo
		result := db.First(&todo, id)
		if result.Error != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
			return
		}
 
		todo.Title = input.Title
		todo.Completed = input.Completed
		db.Save(&todo)
 
		c.JSON(http.StatusOK, todo)
	})
 
	// DELETE /todos/:id
	router.DELETE("/todos/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
			return
		}
 
		var todo Todo
		result := db.First(&todo, id)
		if result.Error != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
			return
		}
 
		db.Delete(&todo)
 
		c.JSON(http.StatusOK, gin.H{"message": "Todo deleted"})
	})
 
	router.Run(":8080")