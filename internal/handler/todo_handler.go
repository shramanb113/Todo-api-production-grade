package handler

import (
	"net/http"

	"todo_api/internal/models"
	"todo_api/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CreateTodoInput struct {
	Title     string `json:"title" binding:"required"`
	Completed *bool  `json:"completed"`
}

type GetTodoByIdInput struct {
	ID string `uri:"id" binding:"required"`
}

type UpdateTodoByIdURI struct {
	ID string `uri:"id" binding:"required,uuid"`
}

type PatchTodoBody struct {
	Title     *string `json:"title"`
	Completed *bool   `json:"completed"`
}





func CreateTodoHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {

		var input CreateTodoInput

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error":   err.Error(),
			})
			return
		}

		// default value
		completed := false
		if input.Completed != nil {
			completed = *input.Completed
		}

		todo, err := repository.CreateTodo(pool, input.Title, completed)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   err.Error(),
			})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"success": true,
			"data":    todo,
		})
	}
}

func GetAllTodosHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {

		todos, err := repository.GetAllTodos(pool)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   "failed to fetch todos",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data":    todos,
		})
	}
}

func GetTodoByIdHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {

		var input GetTodoByIdInput

		if err := c.ShouldBindUri(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error":   err.Error(),
			})
			return
		}

		todoID, err := uuid.Parse(input.ID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error":   "invalid uuid format",
			})
			return
		}



		todo, err := repository.GetTodoById(pool, todoID)
		if err != nil {
			if err == pgx.ErrNoRows {
				c.JSON(http.StatusNotFound, gin.H{
					"success": false,
					"error":   "todo not found",
				})
				return
			}

			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   "failed to fetch todo",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data":    todo,
		})
	}
}





func PatchTodoHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {

		var uri UpdateTodoByIdURI
		if err := c.ShouldBindUri(&uri); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error":   "invalid todo id",
			})
			return
		}

		todoID, err := uuid.Parse(uri.ID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error":   "invalid UUID",
			})
			return
		}

		var body PatchTodoBody
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error":   err.Error(),
			})
			return
		}
		input := models.PatchTodoInput{
			Title:     body.Title,
			Completed: body.Completed,
		}

		todo, err := repository.PatchTodo(pool, todoID, input)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data":    todo,
		})
	}
}

func DeleteTodoHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {

		var uri GetTodoByIdInput
		if err := c.ShouldBindUri(&uri); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error":   "invalid todo id",
			})
			return
		}

		todoID, err := uuid.Parse(uri.ID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error":   "invalid uuid format",
			})
			return
		}

		err = repository.DeleteTodo(pool, todoID)
		if err != nil {
			if err == pgx.ErrNoRows {
				c.JSON(http.StatusNotFound, gin.H{
					"success": false,
					"error":   "todo not found",
				})
				return
			}

			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "todo deleted successfully",
		})
	}
}
