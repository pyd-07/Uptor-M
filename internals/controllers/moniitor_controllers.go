package controllers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pyd-07/Uptor/internals/database"
	"github.com/pyd-07/Uptor/internals/models"
	"github.com/pyd-07/Uptor/internals/repositories"
)

func CreateMonitor(ctx *gin.Context) {
	var request models.CreateMonitorRequest
	err := ctx.ShouldBindJSON(&request)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid request body",
		})
		return
	}
	monitor, err := repositories.CreateMonitor(ctx, database.DB, request)
	if err != nil {
		if err.Error() == "MONITOR_ALREADY_EXISTS" {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"message": "Monitor already exists",
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to create monitor",
		})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Monitor created successfully",
		"monitor": monitor,
	})
}

func GetMonitors(ctx *gin.Context) {
	var request models.GetMonitorsRequest
	err := ctx.ShouldBindQuery(&request)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid request parameters",
		})
		return
	}
	monitors, err := repositories.GetMonitors(ctx, database.DB, request.OrganizationID)
	if err != nil {
		log.Println(err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to get monitors",
		})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"message":  "Monitors retrieved successfully",
		"monitors": monitors,
	})
}