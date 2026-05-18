package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pyd-07/Uptor/internals/database"
	"github.com/pyd-07/Uptor/internals/models"
	"github.com/pyd-07/Uptor/internals/repositories"
)

func DeleteUser(ctx *gin.Context) {
	var request models.DeleteUserRequest
	err := ctx.ShouldBindJSON(&request)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid request body",
		})
		return
	}
	err = repositories.DeleteUserByEmailAndPassword(ctx, database.DB, &request)
	if err != nil {
		if err.Error() == "INVALID_CREDENTIAL" || err.Error() == "USER_NOT_FOUND" {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"message": "Invalid credentials",
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Internal server error",
		})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"message": "User deleted successfully",
	})
}