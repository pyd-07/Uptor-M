package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/pyd-07/Uptor/internals/dto"
	"github.com/pyd-07/Uptor/internals/logging"
	"github.com/pyd-07/Uptor/internals/utils"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")
		parts := strings.Fields(authHeader)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "missing or invalid bearer token"})
			return
		}

		claims, err := utils.ParseJWT(parts[1])
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "invalid token"})
			return
		}

		ctx.Set(contextUserID, claims.Subject)
		requestCtx := logging.WithUserID(ctx.Request.Context(), claims.Subject)
		ctx.Request = ctx.Request.WithContext(requestCtx)
		ctx.Next()
	}
}
