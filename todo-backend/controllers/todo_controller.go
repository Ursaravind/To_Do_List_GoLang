package controllers

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"todo/database"
	"todo/models"
)

// Create a new todo
func CreateTodo(c *gin.Context) {
	var input models.Todo
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	db := database.DB
	if db == nil {
		db = database.Connect()
	}
	if err := db.Create(&input).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create todo"})
		return
	}
	c.JSON(http.StatusCreated, input)
}

// Get all todos
func GetTodos(c *gin.Context) {
	var todos []models.Todo
	db := database.DB
	if db == nil {
		db = database.Connect()
	}
	db.Find(&todos)
	c.JSON(http.StatusOK, todos)
}

// Get single todo by id
func GetTodo(c *gin.Context) {
	id := c.Param("id")
	var todo models.Todo
	db := database.DB
	if db == nil {
		db = database.Connect()
	}
	if err := db.First(&todo, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "todo not found"})
		return
	}
	c.JSON(http.StatusOK, todo)
}

// Update todo
func UpdateTodo(c *gin.Context) {
	id := c.Param("id")
	var todo models.Todo
	db := database.DB
	if db == nil {
		db = database.Connect()
	}
	if err := db.First(&todo, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "todo not found"})
		return
	}

	var input models.Todo
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	todo.Title = input.Title
	todo.Description = input.Description
	todo.Compeleted = input.Compeleted

	db.Save(&todo)
	c.JSON(http.StatusOK, todo)
}

// Delete todo
func DeleteTodo(c *gin.Context) {
	id := c.Param("id")
	db := database.DB
	if db == nil {
		db = database.Connect()
	}
	if err := db.Delete(&models.Todo{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "delete failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": id})
}