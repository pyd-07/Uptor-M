package middleware

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pyd-07/Uptor/internals/dto"
	"github.com/pyd-07/Uptor/internals/models"
	"github.com/pyd-07/Uptor/internals/utils"
)

func RequireOrganizationRole(allowed ...models.OrganizationRole) gin.HandlerFunc {
	allowedRoles := make(map[models.OrganizationRole]struct{}, len(allowed))
	for _, role := range allowed {
		allowedRoles[role] = struct{}{}
	}

	return func(ctx *gin.Context) {
		role, ok := CurrentOrganizationRole(ctx)
		if !ok {
			ctx.AbortWithStatusJSON(http.StatusForbidden, dto.ErrorResponse{Error: "organization membership required"})
			return
		}

		if _, ok := allowedRoles[role]; !ok {
			ctx.AbortWithStatusJSON(http.StatusForbidden, dto.ErrorResponse{Error: "insufficient organization role"})
			return
		}

		ctx.Next()
	}
}

func respondMiddlewareError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, utils.ErrForbidden):
		ctx.AbortWithStatusJSON(http.StatusForbidden, dto.ErrorResponse{Error: "organization access denied"})
	case errors.Is(err, utils.ErrUnauthorized):
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "authentication required"})
	default:
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "internal server error"})
	}
}
