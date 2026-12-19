package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"ecommerce-go/internal/controller"
	"ecommerce-go/internal/middleware"
	"ecommerce-go/internal/model"
	"ecommerce-go/internal/repository"
	"ecommerce-go/internal/service"
)

func main() {
	// 1. Load .env file (ignore error if running in production where env vars are injected by OS)
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, reading system environment variables")
	}

	// Refresh JwtSecret after loading .env
	if secret := os.Getenv("JWT_SECRET"); secret != "" {
		middleware.JwtSecret = []byte(secret)
	}

	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("DB_DSN environment variable is required")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// 2. Connect to MySQL & Auto-Migrate tables
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to MySQL: %v", err)
	}

	if err := db.AutoMigrate(&model.User{}, &model.Product{}, &model.Order{}, &model.OrderItem{}); err != nil {
		log.Fatalf("Failed to migrate database schema: %v", err)
	}

	// 3. Wire Clean Architecture Layers (Repository -> Service -> Controller)
	productRepo := repository.NewGormProductRepository(db)
	productService := service.NewProductService(productRepo)
	productController := controller.NewProductController(productService)

	userRepo := repository.NewGormUserRepository(db)
	userService := service.NewUserService(userRepo)
	userController := controller.NewUserController(userService)

	orderRepo := repository.NewGormOrderRepository(db)
	orderService := service.NewOrderService(orderRepo)
	orderController := controller.NewOrderController(orderService)

	// 4. Register Routes
	mux := http.NewServeMux()

	// Public API routes
	mux.HandleFunc("GET /api/v1/products", productController.GetProducts)
	mux.HandleFunc("POST /api/v1/register", userController.Register)
	mux.HandleFunc("POST /api/v1/login", userController.Login)

	// Admin-only API routes
	mux.HandleFunc("POST /api/v1/products", middleware.AdminOnly(productController.CreateProduct))

	// Authenticated Customer & Admin API routes
	mux.HandleFunc("POST /api/v1/orders", middleware.AuthMiddleware(orderController.PlaceOrder))
	mux.HandleFunc("GET /api/v1/orders", middleware.AuthMiddleware(orderController.GetMyOrders))

	// Serve Frontend Storefront UI
	mux.Handle("/", http.FileServer(http.Dir("./web")))

	// 5. Configure HTTP Server with Timeouts & Graceful Shutdown
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("E-Commerce Server running on http://localhost:%s", port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Wait for Ctrl+C (SIGINT) or termination signal (SIGTERM)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server gracefully...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	log.Println("Server exited cleanly.")
}
