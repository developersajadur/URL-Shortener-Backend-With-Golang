package server

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/developersajadur/url-shortener/internal/config"
	"github.com/developersajadur/url-shortener/internal/delivery/http/routes"
	"github.com/developersajadur/url-shortener/internal/infra/db/postgres_db"
	"github.com/developersajadur/url-shortener/internal/infra/middlewares"
	"github.com/developersajadur/url-shortener/internal/infra/queue"
	"github.com/developersajadur/url-shortener/pkg/helpers"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
)

func RunServer() {
	// 1️⃣ Load env
	config.Init()

		dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		config.ENV.DBUserName,
		config.ENV.DBPassword,
		config.ENV.DBHost,
		config.ENV.DBPort,
		config.ENV.DBName,
	)

	// 2️⃣ Connect DB (sqlx + pgx)
	if err := postgres_db.ConnectDB(dsn); err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}

	

	// 3️⃣ Run migrations (golang-migrate)
	if err := postgres_db.RunMigrations(dsn); err != nil {
		log.Fatalf("Database migration failed: %v", err)
	}

	// 4️⃣ RabbitMQ publisher
	emailPublisher, err := queue.Connect(
		config.ENV.RabbitMqUrl,
	)
	if err != nil {
		log.Fatalf("Failed to create email publisher: %v", err)
	}
	defer emailPublisher.Close()

	// 5️⃣ Router
	r := chi.NewRouter()

	// Global middleware
	r.Use(middlewares.LoggingMiddleware)

	// CORS
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	// Rate limiting
	// r.Use(middlewares.RateLimiter(middlewares.RateLimiterConfig{
	// 	Limit:  100,
	// 	Period: time.Minute,
	// }))

	// Health check
	r.Get("/", func(w http.ResponseWriter, _ *http.Request) {
		helpers.Success(w, http.StatusOK, "URL Shortener API is running", nil)
	})

	// API v1
	r.Route("/api/v1", func(api chi.Router) {
		routes.SetupRoutes(api, postgres_db.DB)
	})

	// 6️⃣ HTTP server
	server := &http.Server{
		Addr:         ":" + config.ENV.Port,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server
	go func() {
		log.Printf("🚀 Server running on port %s\n", config.ENV.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// 7️⃣ Graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("🛑 Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("✅ Server exited gracefully")
}
