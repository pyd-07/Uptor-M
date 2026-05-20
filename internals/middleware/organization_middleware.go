package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pyd-07/Uptor/internals/dto"
	"github.com/pyd-07/Uptor/internals/logging"
	"github.com/pyd-07/Uptor/internals/services"
)

func OrganizationMemberMiddleware(organizations *services.OrganizationService) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		organizationID := ctx.Param("orgID")
		if organizationID == "" {
			ctx.AbortWithStatusJSON(http.StatusBadRequest, dto.ErrorResponse{Error: "organization id is required"})
			return
		}

		userID, ok := CurrentUserID(ctx)
		if !ok {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "authentication required"})
			return
		}

		member, err := organizations.GetMembership(ctx.Request.Context(), organizationID, userID)
		if err != nil {
			respondMiddlewareError(ctx, err)
			return
		}

		ctx.Set(contextOrganizationID, organizationID)
		ctx.Set(contextOrganizationRole, member.Role)
		requestCtx := logging.WithOrganizationID(ctx.Request.Context(), organizationID)
		ctx.Request = ctx.Request.WithContext(requestCtx)
		ctx.Next()
	}
}
