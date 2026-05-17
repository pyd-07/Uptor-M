package controllers

import "github.com/gin-gonic/gin"

func Health(ctx *gin.Context) {
	ctx.JSON(200, gin.H{
		"message": "Uptor is up and running!",
	})
}

func Ping(ctx *gin.Context) {
	ctx.JSON(200, gin.H{
		"message": "Pong",
	})
}
