package api

import (
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/Mnichus3142/Feidipides/database"
	"github.com/gin-gonic/gin"
)

type LinkRequest struct {
	ServiceID     int64  `json:"service_id" example:"1"`
	ServiceName   string `json:"service_name" example:"billing-api"`
	ContainerID   int64  `json:"container_id" example:"1"`
	ContainerName string `json:"container_name" example:"noise"`
}

// ListServiceContainerLinks godoc
// @Summary      List service-container links
// @Tags         links
// @Produce      json
// @Success      200  {array}   database.ServiceContainerLink
// @Failure      500  {object}  ErrorResponse
// @Router       /api/service-containers [get]
func ListServiceContainerLinks(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		items, err := database.ListServiceContainerLinks(c.Request.Context(), db)
		if err != nil {
			slog.Error("failed to list service-container links", "error", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list links"})
			return
		}
		c.JSON(http.StatusOK, items)
	}
}

// GetServiceContainerLink godoc
// @Summary      Get service-container link
// @Tags         links
// @Produce      json
// @Param        id   path      int  true  "Link ID"
// @Success      200  {object}  database.ServiceContainerLink
// @Failure      400  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /api/service-containers/{id} [get]
func GetServiceContainerLink(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := parseIDParam(c)
		if !ok {
			return
		}

		item, err := database.GetServiceContainerLink(c.Request.Context(), db, id)
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Link not found"})
			return
		}
		if err != nil {
			slog.Error("failed to get service-container link", "error", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get link"})
			return
		}
		c.JSON(http.StatusOK, item)
	}
}

// CreateServiceContainerLink godoc
// @Summary      Create service-container link
// @Description  Provide either IDs or names for service and container. Many services may map to one container.
// @Tags         links
// @Accept       json
// @Produce      json
// @Param        body  body      LinkRequest  true  "Link payload"
// @Success      201   {object}  database.ServiceContainerLink
// @Failure      400   {object}  ErrorResponse
// @Failure      409   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /api/service-containers [post]
func CreateServiceContainerLink(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req LinkRequest
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid link data"})
			return
		}

		serviceID, containerID, ok := resolveLinkSides(c, db, req)
		if !ok {
			return
		}

		item, err := database.CreateServiceContainerLink(c.Request.Context(), db, serviceID, containerID)
		if err != nil {
			if isUniqueViolation(err) {
				c.JSON(http.StatusConflict, gin.H{"error": "Link already exists"})
				return
			}
			slog.Error("failed to create service-container link", "error", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create link"})
			return
		}
		c.JSON(http.StatusCreated, item)
	}
}

// UpdateServiceContainerLink godoc
// @Summary      Update service-container link
// @Tags         links
// @Accept       json
// @Produce      json
// @Param        id    path      int          true  "Link ID"
// @Param        body  body      LinkRequest  true  "Link payload"
// @Success      200   {object}  database.ServiceContainerLink
// @Failure      400   {object}  ErrorResponse
// @Failure      404   {object}  ErrorResponse
// @Failure      409   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /api/service-containers/{id} [put]
func UpdateServiceContainerLink(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := parseIDParam(c)
		if !ok {
			return
		}

		var req LinkRequest
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid link data"})
			return
		}

		serviceID, containerID, ok := resolveLinkSides(c, db, req)
		if !ok {
			return
		}

		item, err := database.UpdateServiceContainerLink(c.Request.Context(), db, id, serviceID, containerID)
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Link not found"})
			return
		}
		if err != nil {
			if isUniqueViolation(err) {
				c.JSON(http.StatusConflict, gin.H{"error": "Link already exists"})
				return
			}
			slog.Error("failed to update service-container link", "error", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update link"})
			return
		}
		c.JSON(http.StatusOK, item)
	}
}

// DeleteServiceContainerLink godoc
// @Summary      Delete service-container link
// @Tags         links
// @Param        id   path  int  true  "Link ID"
// @Success      204  "No Content"
// @Failure      400  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /api/service-containers/{id} [delete]
func DeleteServiceContainerLink(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := parseIDParam(c)
		if !ok {
			return
		}

		err := database.DeleteServiceContainerLink(c.Request.Context(), db, id)
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Link not found"})
			return
		}
		if err != nil {
			slog.Error("failed to delete service-container link", "error", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete link"})
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func parseIDParam(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid id"})
		return 0, false
	}
	return id, true
}

func resolveLinkSides(c *gin.Context, db *sql.DB, req LinkRequest) (serviceID, containerID int64, ok bool) {
	req.ServiceName = strings.TrimSpace(req.ServiceName)
	req.ContainerName = strings.TrimSpace(req.ContainerName)

	if req.ServiceID <= 0 && req.ServiceName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "service_id or service_name is required"})
		return 0, 0, false
	}
	if req.ContainerID <= 0 && req.ContainerName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "container_id or container_name is required"})
		return 0, 0, false
	}

	serviceID, err := database.ResolveServiceID(c.Request.Context(), db, req.ServiceID, req.ServiceName)
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "service not found"})
		return 0, 0, false
	}
	if err != nil {
		slog.Error("failed to resolve service", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to resolve service"})
		return 0, 0, false
	}

	containerID, err = database.ResolveContainerID(c.Request.Context(), db, req.ContainerID, req.ContainerName)
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "container not found"})
		return 0, 0, false
	}
	if err != nil {
		slog.Error("failed to resolve container", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to resolve container"})
		return 0, 0, false
	}

	return serviceID, containerID, true
}

func isUniqueViolation(err error) bool {
	return err != nil && strings.Contains(strings.ToLower(err.Error()), "unique")
}
