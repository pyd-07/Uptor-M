package controllers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pyd-07/Uptor/internals/database"
	"github.com/pyd-07/Uptor/internals/models"
	"github.com/pyd-07/Uptor/internals/repositories"
)

func GetMonitorChecks(ctx *gin.Context) {
	var request models.GetMonitorChecksRequest
	err := ctx.ShouldBindQuery(&request)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid query parameters",
		})
		return
	}
	monitorChecks, err := repositories.GetMonitorChecks(ctx, database.DB, request.MonitorId)
	if err != nil {
		log.Println("Error getting monitor checks:", err)
		if err.Error() == "MONITOR_NOT_FOUND" {
			ctx.JSON(http.StatusNotFound, gin.H{
				"message": "Monitor not found",
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to get monitor checks",
		})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Monitor checks retrieved successfully",
		"checks":  monitorChecks,
	})
}