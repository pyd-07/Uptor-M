package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/pyd-07/Uptor/internals/database"
	"github.com/pyd-07/Uptor/internals/models"
	"github.com/pyd-07/Uptor/internals/repositories"
	"github.com/pyd-07/Uptor/internals/utils"
)

func SignUp(ctx *gin.Context) {
	var request models.SignUpRequest
	err := ctx.ShouldBindJSON(&request)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid Request Body",
		})
		return
	}

	hashedPassword, err := utils.HashPassword(request.Password)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to hash password",
		})
		return
	}

	organization, err := repositories.GetOrganizationByName(ctx, database.DB, request.OrganizationName)
	if err != nil {

		if err == pgx.ErrNoRows {
			ctx.JSON(http.StatusNotFound, gin.H{
				"message": "Organization not found",
			})
			return
		}

		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Internal Server Error",
		})
		return
	}

	user := &models.User{
		Name:           request.Name,
		Email:          request.Email,
		Password:       hashedPassword,
		OrganizationId: organization.ID,
	}

	err = repositories.CreateUser(ctx, database.DB, user)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Internal server error",
		})
		return
	}
	

	ctx.JSON(http.StatusOK, gin.H{
		"message": "User created successfully",
	})
}

