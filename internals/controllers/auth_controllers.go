package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pyd-07/Uptor/internals/dto"
	"github.com/pyd-07/Uptor/internals/services"
)

type AuthController struct {
	auth *services.AuthService
}

func NewAuthController(auth *services.AuthService) *AuthController {
	return &AuthController{auth: auth}
}

func (c *AuthController) SignUp(ctx *gin.Context) {
	var request dto.SignUpRequest
	if !bindJSON(ctx, &request) {
		return
	}

	response, err := c.auth.SignUp(ctx.Request.Context(), request)
	if err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, response)
}

func (c *AuthController) SignIn(ctx *gin.Context) {
	var request dto.SignInRequest
	if !bindJSON(ctx, &request) {
		return
	}

	response, err := c.auth.SignIn(ctx.Request.Context(), request)
	if err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, response)
}
