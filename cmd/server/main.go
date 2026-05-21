package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"

	"github.com/asssoygo/pharmacy-api-gateway/config"
	"github.com/asssoygo/pharmacy-api-gateway/internal/client"
	"github.com/asssoygo/pharmacy-api-gateway/internal/handler"
	"github.com/asssoygo/pharmacy-api-gateway/internal/middleware"
)

func main() {
	cfg := config.Load()

	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})

	productClient, err := client.NewProductClient(cfg.ProductServiceAddr)
	if err != nil {
		log.Fatalf("failed to connect to product service: %v", err)
	}
	defer productClient.Close()

	orderClient, err := client.NewOrderClient(cfg.OrderServiceAddr)
	if err != nil {
		log.Fatalf("failed to connect to order service: %v", err)
	}
	defer orderClient.Close()

	paymentClient, err := client.NewPaymentClient(cfg.PaymentServiceAddr)
	if err != nil {
		log.Fatalf("failed to connect to payment service: %v", err)
	}
	defer paymentClient.Close()

	r := gin.New()
	r.RedirectTrailingSlash = false
	r.RedirectFixedPath = false
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"*"},
		AllowCredentials: false,
	}))
	r.Use(middleware.Logger())
	r.Use(middleware.Metrics())
	r.Use(middleware.RateLimit(rdb))
	r.Use(gin.Recovery())

	r.GET("/metrics", gin.WrapH(promhttp.Handler()))
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	v1 := r.Group("/api/v1")

	productHandler := handler.NewProductHandler(productClient.Client)
	productHandler.RegisterRoutes(v1.Group("/products"))

	orderHandler := handler.NewOrderHandler(orderClient.Client)
	orderHandler.RegisterRoutes(v1.Group("/orders"))

	paymentHandler := handler.NewPaymentHandler(paymentClient.Client)
	paymentHandler.RegisterRoutes(v1.Group("/payments"))

	for _, route := range r.Routes() {
		fmt.Printf("Route: %s %s\n", route.Method, route.Path)
	}
	log.Printf("pharmacy-api-gateway listening on :%s", cfg.HTTPPort)
	if err := r.Run(":" + cfg.HTTPPort); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
