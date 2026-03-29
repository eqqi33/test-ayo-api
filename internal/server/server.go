package server

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"test-ayo/internal/config"
	"test-ayo/internal/handlers"
	"test-ayo/internal/middleware"
	"test-ayo/internal/repositories"
	"test-ayo/internal/services"
	"test-ayo/pkg/database"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Server struct {
	cfg    *config.Config
	router *gin.Engine
	http   *http.Server
	db     *database.DB
}

func NewServer(cfg *config.Config) *Server {
	return &Server{cfg: cfg}
}

func (s *Server) Start() error {
	db, err := database.NewDatabase(&s.cfg.Database, s.cfg.Server.Env)
	if err != nil {
		return fmt.Errorf("database init failed: %w", err)
	}
	s.db = db

	s.setupRouter()

	s.http = &http.Server{
		Addr:         ":" + s.cfg.Server.Port,
		Handler:      s.router,
		ReadTimeout:  s.cfg.Server.ReadTimeout,
		WriteTimeout: s.cfg.Server.WriteTimeout,
		IdleTimeout:  s.cfg.Server.IdleTimeout,
	}

	log.Printf("Server starting on port %s", s.cfg.Server.Port)
	return s.http.ListenAndServe()
}

func (s *Server) Shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if s.http != nil {
		if err := s.http.Shutdown(ctx); err != nil {
			return err
		}
	}

	if s.db != nil {
		return s.db.Close()
	}

	return nil
}

func (s *Server) setupRouter() {
	if s.cfg.Server.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.Logger())
	r.Use(middleware.CORS(s.cfg.Server.Env, s.cfg.Server.AllowedOrigins))
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.RequestSizeLimiter(5 << 20)) // 5MB limit
	r.Use(middleware.RateLimiter(10, 30))         // 10 req/s per IP, burst 30

	// ─── Dependency Injection ──────────────────────────────────────────────
	gormDB := s.db.DB

	userRepo := repositories.NewUserRepository(gormDB)
	sessionRepo := repositories.NewUserSessionRepository(gormDB)
	teamRepo := repositories.NewTeamRepository(gormDB)
	playerRepo := repositories.NewPlayerRepository(gormDB)
	matchRepo := repositories.NewMatchRepository(gormDB)
	goalRepo := repositories.NewGoalRepository(gormDB)

	authSvc := services.NewAuthService(userRepo, sessionRepo, s.cfg)
	teamSvc := services.NewTeamService(teamRepo)
	playerSvc := services.NewPlayerService(playerRepo, teamRepo)
	matchSvc := services.NewMatchService(matchRepo, teamRepo, playerRepo, goalRepo)
	reportSvc := services.NewReportService(matchRepo, goalRepo)

	authH := handlers.NewAuthHandler(authSvc)
	teamH := handlers.NewTeamHandler(teamSvc)
	playerH := handlers.NewPlayerHandler(playerSvc)
	matchH := handlers.NewMatchHandler(matchSvc)
	reportH := handlers.NewReportHandler(reportSvc)

	// ─── Routes ───────────────────────────────────────────────────────────
	r.GET("/health", s.healthCheck)

	api := r.Group("/api/v1")
	{
		// Auth (public) — stricter rate limit to mitigate brute-force/credential-stuffing
		auth := api.Group("/auth")
		auth.Use(middleware.RateLimiter(1, 5)) // 1 req/s per IP, burst 5
		{
			auth.POST("/register", authH.Register)
			auth.POST("/login", authH.Login)
			auth.POST("/logout", middleware.AuthMiddleware(authSvc), authH.Logout)
		}

		// Protected routes
		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware(authSvc))
		{
			// Teams
			teams := protected.Group("/teams")
			{
				teams.POST("", teamH.Create)
				teams.GET("", teamH.GetAll)
				teams.GET("/:id", teamH.GetByID)
				teams.PUT("/:id", teamH.Update)
				teams.DELETE("/:id", teamH.Delete)

				// Players nested under teams
				teams.POST("/:id/players", playerH.Create)
				teams.GET("/:id/players", playerH.GetByTeam)
			}

			// Players (by ID, team-agnostic)
			players := protected.Group("/players")
			{
				players.GET("/:id", playerH.GetByID)
				players.PUT("/:id", playerH.Update)
				players.DELETE("/:id", playerH.Delete)
			}

			// Matches
			matches := protected.Group("/matches")
			{
				matches.POST("", matchH.Create)
				matches.GET("", matchH.GetAll)
				matches.GET("/:id", matchH.GetByID)
				matches.PUT("/:id", matchH.Update)
				matches.DELETE("/:id", matchH.Delete)
				matches.POST("/:id/result", matchH.ReportResult)
				matches.GET("/:id/result", matchH.GetResult)
			}

			// Reports
			reports := protected.Group("/reports")
			{
				reports.GET("/matches", reportH.GetAll)
				reports.GET("/matches/:id", reportH.GetByMatchID)
			}
		}
	}

	// ─── Swagger UI ───────────────────────────────────────────────────────────
	if s.cfg.Server.Env != "production" {
		r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	s.router = r
}

func (s *Server) healthCheck(c *gin.Context) {
	status := "healthy"
	if err := s.db.HealthCheck(); err != nil {
		status = "unhealthy"
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status":    status,
			"timestamp": time.Now().Format(time.RFC3339),
			"database":  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":    status,
		"timestamp": time.Now().Format(time.RFC3339),
		"database":  "connected",
	})
}
