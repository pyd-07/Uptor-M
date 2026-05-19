package controllers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pyd-07/Uptor/internals/dto"
	"github.com/pyd-07/Uptor/internals/utils"
)

func bindJSON(ctx *gin.Context, request any) bool {
	if err := ctx.ShouldBindJSON(request); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid request body"})
		return false
	}
	return true
}

func bindQuery(ctx *gin.Context, request any) bool {
	if err := ctx.ShouldBindQuery(request); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid query parameters"})
		return false
	}
	return true
}

func respondError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, utils.ErrInvalidCredentials):
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "invalid credentials"})
	case errors.Is(err, utils.ErrUnauthorized):
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "authentication required"})
	case errors.Is(err, utils.ErrForbidden):
		ctx.JSON(http.StatusForbidden, dto.ErrorResponse{Error: "forbidden"})
	case errors.Is(err, utils.ErrNotFound):
		ctx.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "resource not found"})
	case errors.Is(err, utils.ErrConflict):
		ctx.JSON(http.StatusConflict, dto.ErrorResponse{Error: "resource already exists"})
	default:
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "internal server error"})
	}
}
