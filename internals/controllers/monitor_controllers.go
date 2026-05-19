package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pyd-07/Uptor/internals/dto"
	"github.com/pyd-07/Uptor/internals/middleware"
	"github.com/pyd-07/Uptor/internals/services"
)

type MonitorController struct {
	monitors *services.MonitorService
}

func NewMonitorController(monitors *services.MonitorService) *MonitorController {
	return &MonitorController{monitors: monitors}
}

func (c *MonitorController) Create(ctx *gin.Context) {
	var request dto.CreateMonitorRequest
	if !bindJSON(ctx, &request) {
		return
	}

	organizationID, _ := middleware.CurrentOrganizationID(ctx)
	monitor, err := c.monitors.Create(ctx.Request.Context(), organizationID, request)
	if err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"monitor": monitor})
}

func (c *MonitorController) List(ctx *gin.Context) {
	var query dto.ListMonitorsQuery
	if !bindQuery(ctx, &query) {
		return
	}

	organizationID, _ := middleware.CurrentOrganizationID(ctx)
	monitors, err := c.monitors.List(ctx.Request.Context(), organizationID, query)
	if err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"monitors": monitors})
}

func (c *MonitorController) Delete(ctx *gin.Context) {
	organizationID, _ := middleware.CurrentOrganizationID(ctx)
	if err := c.monitors.Delete(ctx.Request.Context(), organizationID, ctx.Param("monitorID")); err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, dto.MessageResponse{Message: "monitor deleted"})
}

func (c *MonitorController) ListChecks(ctx *gin.Context) {
	var query dto.ListMonitorChecksQuery
	if !bindQuery(ctx, &query) {
		return
	}

	organizationID, _ := middleware.CurrentOrganizationID(ctx)
	checks, err := c.monitors.ListChecks(ctx.Request.Context(), organizationID, query)
	if err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"checks": checks})
}
