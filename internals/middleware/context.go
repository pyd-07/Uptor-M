package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/pyd-07/Uptor/internals/models"
)

const (
	contextUserID           = "user_id"
	contextOrganizationID   = "organization_id"
	contextOrganizationRole = "organization_role"
)

func CurrentUserID(ctx *gin.Context) (string, bool) {
	userID, ok := ctx.Get(contextUserID)
	if !ok {
		return "", false
	}

	value, ok := userID.(string)
	return value, ok && value != ""
}

func CurrentOrganizationID(ctx *gin.Context) (string, bool) {
	organizationID, ok := ctx.Get(contextOrganizationID)
	if !ok {
		return "", false
	}

	value, ok := organizationID.(string)
	return value, ok && value != ""
}

func CurrentOrganizationRole(ctx *gin.Context) (models.OrganizationRole, bool) {
	role, ok := ctx.Get(contextOrganizationRole)
	if !ok {
		return "", false
	}

	value, ok := role.(models.OrganizationRole)
	return value, ok && value != ""
}
