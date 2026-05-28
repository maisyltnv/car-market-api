package router

import (
	"github.com/carmarket/api/internal/delivery/http/handler"
	"github.com/carmarket/api/internal/delivery/http/middleware"
	"github.com/carmarket/api/internal/domain"
	"github.com/carmarket/api/pkg/jwt"
	"github.com/gin-gonic/gin"
)

// Setup registers all API routes.
func Setup(
	r *gin.Engine,
	jwtMgr *jwt.Manager,
	auth *handler.AuthHandler,
	cars *handler.CarHandler,
	inspections *handler.InspectionHandler,
	admin *handler.AdminHandler,
	uploadDir string,
) {
	r.Static("/uploads", uploadDir)

	v1 := r.Group("/api/v1")
	{
		// Auth (public)
		authGroup := v1.Group("/auth")
		{
			authGroup.POST("/otp/send", auth.SendOTP)
			authGroup.POST("/register", auth.Register)
			authGroup.POST("/login", auth.Login)
		}

		// Cars (public read)
		carGroup := v1.Group("/cars")
		{
			carGroup.GET("", cars.List)
			carGroup.GET("/:id", cars.GetByID)
			carGroup.GET("/:id/inspection", inspections.GetByCarID)

			// Protected write
			protected := carGroup.Group("")
			protected.Use(middleware.AuthMiddleware(jwtMgr))
			{
				protected.POST("", cars.Create)
				protected.POST("/:id/inspection",
					middleware.RequireRoles(domain.RoleInspector, domain.RoleAdmin),
					inspections.Create,
				)
			}
		}

		// Admin portal API
		adminGroup := v1.Group("/admin")
		adminGroup.Use(middleware.AuthMiddleware(jwtMgr))
		adminGroup.Use(middleware.RequireRoles(domain.RoleAdmin, domain.RoleInspector))
		{
			adminGroup.GET("/dashboard", admin.DashboardMetrics)
			adminGroup.GET("/cars/pending", admin.PendingQueue)
			adminGroup.PATCH("/cars/:id/approve", admin.ApproveCar)
			adminGroup.PATCH("/cars/:id/reject", admin.RejectCar)
			adminGroup.PATCH("/cars/:id/assign", admin.AssignInspector)
		}
	}

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
}
