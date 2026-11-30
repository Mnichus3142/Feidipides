package api

import (
	"database/sql"
	"log/slog"
	"net/http"

	"github.com/Mnichus3142/Feidipides/database"
	"github.com/gin-gonic/gin"
)

// ListContainers godoc
// @Summary      List containers
// @Tags         catalog
// @Produce      json
// @Success      200  {array}   database.Container
// @Failure      500  {object}  ErrorResponse
// @Router       /api/containers [get]
func ListContainers(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		items, err := database.ListContainers(c.Request.Context(), db)
		if err != nil {
			slog.Error("failed to list containers", "error", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list containers"})
			return
		}
		c.JSON(http.StatusOK, items)
	}
}

// ListServices godoc
// @Summary      List services
// @Tags         catalog
// @Produce      json
// @Success      200  {array}   database.Service
// @Failure      500  {object}  ErrorResponse
// @Router       /api/services [get]
func ListServices(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		items, err := database.ListServices(c.Request.Context(), db)
		if err != nil {
			slog.Error("failed to list services", "error", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list services"})
			return
		}
		c.JSON(http.StatusOK, items)
	}
}
