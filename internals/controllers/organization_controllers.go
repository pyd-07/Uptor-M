package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pyd-07/Uptor/internals/dto"
	"github.com/pyd-07/Uptor/internals/middleware"
	"github.com/pyd-07/Uptor/internals/services"
	"github.com/pyd-07/Uptor/internals/utils"
)

type OrganizationController struct {
	organizations *services.OrganizationService
}

func NewOrganizationController(organizations *services.OrganizationService) *OrganizationController {
	return &OrganizationController{organizations: organizations}
}

func (c *OrganizationController) Create(ctx *gin.Context) {
	var request dto.CreateOrganizationRequest
	if !bindJSON(ctx, &request) {
		return
	}

	userID, ok := middleware.CurrentUserID(ctx)
	if !ok {
		respondError(ctx, utils.ErrUnauthorized)
		return
	}

	organization, err := c.organizations.Create(ctx.Request.Context(), userID, request)
	if err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"organization": organization})
}

func (c *OrganizationController) List(ctx *gin.Context) {
	userID, ok := middleware.CurrentUserID(ctx)
	if !ok {
		respondError(ctx, utils.ErrUnauthorized)
		return
	}

	organizations, err := c.organizations.ListForUser(ctx.Request.Context(), userID)
	if err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"organizations": organizations})
}

func (c *OrganizationController) Delete(ctx *gin.Context) {
	userID, ok := middleware.CurrentUserID(ctx)
	if !ok {
		respondError(ctx, utils.ErrUnauthorized)
		return
	}

	if err := c.organizations.Delete(ctx.Request.Context(), userID, ctx.Param("orgID")); err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, dto.MessageResponse{Message: "organization deleted"})
}

func (c *OrganizationController) AddMember(ctx *gin.Context) {
	var request dto.AddOrganizationMemberRequest
	if !bindJSON(ctx, &request) {
		return
	}

	userID, ok := middleware.CurrentUserID(ctx)
	if !ok {
		respondError(ctx, utils.ErrUnauthorized)
		return
	}

	member, err := c.organizations.AddMember(ctx.Request.Context(), userID, ctx.Param("orgID"), request)
	if err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"member": member})
}
