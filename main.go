package main

import (
	"net/http"

	"github.com/Mnichus3142/Feidipides/middleware"
	"github.com/gin-gonic/gin"
)

func main() {
	middleware.LoadBlacklist()

	jobsChannel := make(chan map[string]interface{}, 100)

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	api := r.Group("/api")
	api.Use(middleware.Middleware())
	{
		api.POST("/alerts", func(c *gin.Context) {
			var job map[string]interface{}
			if err := c.BindJSON(&job); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid job data"})
				return
			}

			jobsChannel <- job

			//println("Received job:", jobsChannel)

			c.JSON(http.StatusOK, gin.H{"status": "Job received"})
		})
	}

	r.Run()
}
