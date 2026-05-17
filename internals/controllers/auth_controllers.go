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

	id, _, _ := repositories.GetUserByEmail(ctx, database.DB, request.Email)
	
	if id != "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "User already exists",
		})
		return
	}
	user := &models.User{
		Name:     request.Name,
		Email:    request.Email,
		Password: hashedPassword,
	}

	userId, err := repositories.CreateUser(ctx, database.DB, user)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Internal server error",
		})
		return
	}
	
	token, err := utils.GenerateJWT(userId, request.Email)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Internal server error",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "User created successfully",
		"token":   token,
	})
}

func SignIn(ctx *gin.Context) {
	var request models.SignInRequest
	err := ctx.ShouldBindJSON(&request)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid Request Body",
		})
		return
	}

	userId, user, err := repositories.GetUserByEmail(ctx, database.DB, request.Email)
	if err != nil {
		if err == pgx.ErrNoRows {
			ctx.JSON(http.StatusNotFound, gin.H{
				"message": "User not found",
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Internal Server Error",
		})
		return
	}

	token, err := utils.GenerateJWT(userId, request.Email)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Internal server error",
		})
		return
	}

	if utils.ComparePasswordHash(user.Password, request.Password) {
		ctx.JSON(http.StatusOK, gin.H{
			"message": "User signed in successfully",
			"token":   token,
		})
		return
	}
	
	ctx.JSON(http.StatusUnauthorized, gin.H{
		"message": "Invalid credentials",
	})
}