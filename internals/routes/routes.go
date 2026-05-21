package routes

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pyd-07/Uptor/internals/controllers"
	"github.com/pyd-07/Uptor/internals/middleware"
	"github.com/pyd-07/Uptor/internals/models"
	"github.com/pyd-07/Uptor/internals/repositories"
	"github.com/pyd-07/Uptor/internals/services"
)

func SetupRoutes(db *pgxpool.Pool, logger *slog.Logger) *gin.Engine {
	router := gin.New()
	router.Use(
		middleware.CORSMiddleware(),
		middleware.RequestLoggingMiddleware(logger),
		middleware.PanicRecoveryMiddleware(logger),
	)

	userRepository := repositories.NewUserRepository(db)
	organizationRepository := repositories.NewOrganizationRepository(db)
	monitorRepository := repositories.NewMonitorRepository(db)
	monitorCheckRepository := repositories.NewMonitorCheckRepository(db)

	authService := services.NewAuthService(userRepository)
	userService := services.NewUserService(userRepository)
	organizationService := services.NewOrganizationService(db, organizationRepository, userRepository)
	monitorService := services.NewMonitorService(db, monitorRepository, monitorCheckRepository)

	authController := controllers.NewAuthController(authService)
	userController := controllers.NewUserController(userService)
	organizationController := controllers.NewOrganizationController(organizationService)
	monitorController := controllers.NewMonitorController(monitorService)

	router.GET("/", controllers.Health)
	router.GET("/ping", controllers.Ping)

	auth := router.Group("/auth")
	{
		auth.POST("/signup", authController.SignUp)
		auth.POST("/signin", authController.SignIn)
	}

	protected := router.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.DELETE("/users/me", userController.DeleteMe)

		protected.GET("/organizations", organizationController.List)
		protected.POST("/organizations", organizationController.Create)

		organizationRoutes := protected.Group("/organizations/:orgID")
		organizationRoutes.Use(middleware.OrganizationMemberMiddleware(organizationService))
		{
			organizationRoutes.DELETE(
				"",
				middleware.RequireOrganizationRole(models.OrganizationRoleOwner),
				organizationController.Delete,
			)

			organizationRoutes.POST(
				"/members",
				middleware.RequireOrganizationRole(models.OrganizationRoleOwner, models.OrganizationRoleAdmin),
				organizationController.AddMember,
			)

			organizationRoutes.GET("/monitors", monitorController.List)
			organizationRoutes.POST(
				"/monitors",
				middleware.RequireOrganizationRole(
					models.OrganizationRoleOwner,
					models.OrganizationRoleAdmin,
					models.OrganizationRoleMember,
				),
				monitorController.Create,
			)
			organizationRoutes.DELETE(
				"/monitors/:monitorID",
				middleware.RequireOrganizationRole(models.OrganizationRoleOwner, models.OrganizationRoleAdmin),
				monitorController.Delete,
			)

			organizationRoutes.GET("/monitor-checks", monitorController.ListChecks)
		}
	}

	return router
}
