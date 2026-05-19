package middlewares

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func OrganizationMemberMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		organizationId := ctx.Param("orgID")
		if organizationId == "" {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"message": "Organization ID is required",
			})
			ctx.Abort()
			return
		}
		userId, exists := ctx.Get("user_id")
		if !exists {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "User not authenticated",
			})
			return
		}
		
		ctx.Next()
	}
}