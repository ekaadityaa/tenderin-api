package app

import (
	"tenderin-api/internal/handler"

	"github.com/gin-gonic/gin"
)

type Deps struct {
	Auth    *handler.AuthHandler
	Plans   *handler.PlanHandler
	LPSE    *handler.LPSEHandler
	Subs    *handler.SubscriptionHandler
	Filters *handler.FilterHandler
	Tenders *handler.TenderHandler

	AuthMiddleware   gin.HandlerFunc
	MeHandler        gin.HandlerFunc
	subFilterHandler *handler.SubscriptionFilterHandler
}

func RegisterRoutes(r *gin.Engine, deps Deps) {
	api := r.Group("/api/v1")

	auth := api.Group("/auth")
	{
		auth.POST("/register", deps.Auth.Register)
		auth.POST("/login", deps.Auth.Login)
		auth.POST("/refresh", deps.Auth.Refresh)
		auth.POST("/logout", deps.Auth.Logout)
	}

	protected := api.Group("/")
	protected.Use(deps.AuthMiddleware)

	protected.GET("/me", deps.MeHandler)
	protected.GET("/plans", deps.Plans.List)
	protected.GET("/lpse", deps.LPSE.List)

	protected.POST("/subscriptions", deps.Subs.Create)
	protected.GET("/subscriptions", deps.Subs.List)
	protected.DELETE("/subscriptions/:id", deps.Subs.Delete)

	protected.PUT("/filters", deps.Filters.Upsert)
	protected.GET("/tenders", deps.Tenders.List)
	protected.GET("/subscriptions/:id/filter", subFilterHandler.Get)
	protected.PUT("/subscriptions/:id/filter", subFilterHandler.Upsert)
	protected.DELETE("/subscriptions/:id/filter", subFilterHandler.Delete)

	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
}
