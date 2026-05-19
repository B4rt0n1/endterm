package main

import (
	"product-service/internal/handler"
	"product-service/internal/model"
	"product-service/internal/repository"
	"product-service/internal/service"
	"product-service/pkg/database"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"product-service/internal/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	db := database.ConnectDB()

	db.AutoMigrate(&model.Product{})

	productRepo := repository.NewProductRepository(db)
	productService := service.NewProductService(productRepo)
	productHandler := handler.NewProductHandler(productService)

	router := gin.Default()

	router.Use(middleware.PrometheusMiddleware("product-service"))
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	products := router.Group("/products")
	{
		products.POST("", productHandler.Create)
		products.GET("", productHandler.GetAll)
		products.GET("/:id", productHandler.GetByID)
		products.PUT("/:id", productHandler.Update)
		products.DELETE("/:id", productHandler.Delete)
	}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	router.Run(":8083")
}
