package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"github.com/tomimulhartono/golang-rest-api/internal/database"
	"github.com/tomimulhartono/golang-rest-api/internal/product"
)

func main() {
	db, err := database.Connect()
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}

	if err := db.AutoMigrate(&product.Product{}); err != nil {
		log.Fatalf("migrate database: %v", err)
	}

	r := gin.Default()
	if err := r.SetTrustedProxies(nil); err != nil {
		log.Fatal(err)
	}

	h := product.NewHandler(db)
	api := r.Group("/api/products")
	{
		api.GET("", h.Index)
		api.GET("/:id", h.Show)
		api.POST("", h.Create)
		api.PUT("/:id", h.Update)
		api.DELETE("/:id", h.Delete)
	}

	if err := r.Run(); err != nil {
		log.Fatal(err)
	}
}
