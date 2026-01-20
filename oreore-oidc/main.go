package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"oreore-oidc/oreore-oidc/handler"
)

func main() {
	// Load environment variables from .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Create Echo instance
	e := echo.New()

	// Setup middleware
	e.Use(middleware.Logger())  // Log all requests
	e.Use(middleware.Recover()) // Recover from panics

	// Register OIDC routes
	registerRoutes(e)

	// Get server configuration from environment
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}
	host := os.Getenv("SERVER_HOST")
	if host == "" {
		host = "localhost"
	}

	// Start server in a goroutine
	go func() {
		addr := host + ":" + port
		log.Printf("Starting OIDC Provider server on %s", addr)
		if err := e.Start(addr); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := e.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited gracefully")
}

// registerRoutes registers all OIDC endpoints
func registerRoutes(e *echo.Echo) {
	// OIDC Discovery and JWKS endpoints (under /.well-known/)
	wellKnown := e.Group("/.well-known")
	wellKnown.GET("/openid-configuration", handler.DiscoveryHandler)
	wellKnown.GET("/jwks.json", handler.JWKSHandler)

	// OAuth 2.0 / OIDC protocol endpoints
	oauth := e.Group("/oauth")
	oauth.GET("/authorize", handler.AuthorizeHandler)
	oauth.POST("/token", handler.TokenHandler)
	oauth.GET("/userinfo", handler.UserInfoHandler)

	// Root endpoint for health check
	e.GET("/", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"message": "OIDC Provider is running",
			"status":  "ok",
		})
	})
}
