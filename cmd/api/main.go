package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"

	"tenderin-api/internal/app"
	"tenderin-api/internal/core/config"
	"tenderin-api/internal/core/db"
	corejwt "tenderin-api/internal/core/jwt"
	"tenderin-api/internal/core/middleware"
	"tenderin-api/internal/handler"
	"tenderin-api/internal/repository/mysql"
	"tenderin-api/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	conn, err := db.Connect(cfg)
	if err != nil {
		log.Fatal(err)
	}

	j := corejwt.New(cfg)

	// repositories
	userRepo := mysql.NewUserRepo(conn)
	planRepo := mysql.NewPlanRepo(conn)
	refreshRepo := mysql.NewRefreshTokenRepo(conn)
	lpseRepo := mysql.NewLPSERepo(conn)
	subRepo := mysql.NewSubscriptionRepo(conn)
	filterRepo := mysql.NewFilterRepo(conn)
	tenderRepo := mysql.NewTenderRepo(conn)

	// services
	authSvc := service.NewAuthService(userRepo, planRepo, refreshRepo, j)
	planSvc := service.NewPlanService(planRepo)
	lpseSvc := service.NewLPSEService(lpseRepo)
	subSvc := service.NewSubscriptionService(subRepo, lpseRepo)
	filterSvc := service.NewFilterService(filterRepo)
	tenderSvc := service.NewTenderService(tenderRepo, subRepo)

	// handlers
	authH := handler.NewAuthHandler(authSvc)
	planH := handler.NewPlanHandler(planSvc)
	lpseH := handler.NewLPSEHandler(lpseSvc)
	subH := handler.NewSubscriptionHandler(subSvc)
	filterH := handler.NewFilterHandler(filterSvc)
	tenderH := handler.NewTenderHandler(tenderSvc)

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	deps := app.Deps{
		Auth:           authH,
		Plans:          planH,
		LPSE:           lpseH,
		Subs:           subH,
		Filters:        filterH,
		Tenders:        tenderH,
		AuthMiddleware: middleware.Auth(j, userRepo),
		MeHandler:      middleware.Me(),
	}
	app.RegisterRoutes(r, deps)

	addr := fmt.Sprintf(":%d", cfg.Port)
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}
