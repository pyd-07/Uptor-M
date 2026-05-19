package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/pyd-07/Uptor/internals/controllers"
)

func SetupRoutes(router *gin.Engine) {

	// health routes
	router.GET("/", controllers.Health)
	router.GET("/ping", controllers.Ping)

	// auth routes
	router.POST("auth/signup", controllers.SignUp)
	router.POST("auth/signin", controllers.SignIn)

	// organization routes
	router.POST("org/create", controllers.CreateOrganization)
	router.DELETE("org/delete", controllers.DeleteOrganization)

	// user routes
	router.DELETE("user/delete", controllers.DeleteUser)

	// monitor routes
	router.POST("monitor/create", controllers.CreateMonitor)
	router.GET("/monitors", controllers.GetMonitors)
	router.DELETE("/monitor/delete", controllers.DeleteMonitor)

	// monitor_checks routes
	router.GET("/monitor_checks", controllers.GetMonitorChecks)
}
