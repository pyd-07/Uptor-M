package controllers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pyd-07/Uptor/internals/database"
	"github.com/pyd-07/Uptor/internals/models"
	"github.com/pyd-07/Uptor/internals/repositories"
)

func CreateOrganization(ctx *gin.Context) {
	var request models.CreateOrganizationRequest
	err := ctx.ShouldBindJSON(&request)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid Request Body",
		})
		return
	}
	organization := &models.Organization{
		Name:    request.Name,
		Email:   request.OrganizationEmail,
		OwnerID: request.OwnerID,
	}
	err = repositories.CreateOrganization(ctx.Request.Context(), database.DB, organization)
	log.Printf("Error: %v", err)
	if err != nil {
		if err.Error() == "ORG_EXISTS" {
			ctx.JSON(http.StatusConflict, gin.H{
				"message": "Organization already exists",
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to create organization",
		})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Organization created successfully",
	})

}

func DeleteOrganization(ctx *gin.Context) {
	var request models.DeleteOrganizationRequest
	err := ctx.ShouldBindJSON(&request)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid Request Body",
		})
		return
	}
	err = repositories.DeleteOrganization(ctx, database.DB, &request)
	if err != nil {
		if err.Error() == "ORG_NOT_FOUND" {
			ctx.JSON(http.StatusNotFound, gin.H{
				"message": "Organization not found",
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to delete organization",
		})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Organization deleted successfully",
	})
}