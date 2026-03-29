// @title           Football Team Management API
// @version         1.0
// @description     REST API untuk manajemen tim sepak bola amatir Perusahaan XYZ.
// @termsOfService  http://swagger.io/terms/

// @contact.name   Perusahaan XYZ
// @contact.email  admin@xyz.com

// @license.name  MIT

// @host      localhost:8080
// @BasePath  /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Masukkan token dalam format: Bearer {token}

package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"

	_ "test-ayo/docs/swagger"
	"test-ayo/internal/config"
	"test-ayo/internal/server"
)

func main() {
	// Load .env file (ignore error in production where env vars are set externally)
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, reading environment variables")
	}

	cfg := config.Load()

	srv := server.NewServer(cfg)

	go func() {
		if err := srv.Start(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	log.Printf("Football API server running on port %s [%s]", cfg.Server.Port, cfg.Server.Env)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	if err := srv.Shutdown(); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited gracefully")
}
