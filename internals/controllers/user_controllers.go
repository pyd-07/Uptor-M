package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pyd-07/Uptor/internals/database"
	"github.com/pyd-07/Uptor/internals/repositories"
)

func DeleteUser(ctx *gin.Context) {
	userId, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"message": "User not found",
		})
		return
	}
	err := repositories.DeleteUserById(ctx, database.DB, userId.(string))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Internal server error",
		})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"message": "User deleted successfully",
	})
}