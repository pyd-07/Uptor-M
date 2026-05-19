package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/pyd-07/Uptor/internals/controllers"
	"github.com/pyd-07/Uptor/internals/middlewares"
)

func SetupRoutes(router *gin.Engine) {


	// Health Routes
	router.GET("/", controllers.Health)
	router.GET("/ping", controllers.Ping)

	// Auth Routes
	auth := router.Group("/auth")
	{
		auth.POST("/signup", controllers.SignUp)
		auth.POST("/signin", controllers.SignIn)
	}

	// Protected Routes
	protected := router.Group("/")
	protected.Use(middlewares.AuthMiddleWare())

	{
		// User Routes
		protected.DELETE("/users/me", controllers.DeleteUser)

		// Organization Routes
		protected.POST("/organizations", controllers.CreateOrganization)

		protected.DELETE(
			"/organizations/:orgID",
			controllers.DeleteOrganization,
		)

		// Organization Scoped Routes
		orgRoutes := protected.Group("/organizations/:orgID")

		// orgRoutes.Use(
		// 	middlewares.OrganizationMemberMiddleware(),
		// )

		{
			// Monitor Routes
			orgRoutes.POST(
				"/monitors",
				controllers.CreateMonitor,
			)
			orgRoutes.GET(
				"/monitors",
				controllers.GetMonitors,
			)
			orgRoutes.DELETE(
				"/monitors/:monitorID",
				controllers.DeleteMonitor,
			)

			// Monitor Checks
			orgRoutes.GET(
				"/monitor-checks",
				controllers.GetMonitorChecks,
			)
		}
	}
}