// Package server wires the HTTP routes, middleware and security controls.
package server

import (
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/tomimulhartono/golang-rest-api/internal/product"
)

// MaxBodyBytes caps request bodies so a client cannot exhaust memory.
const MaxBodyBytes = 1 << 20

// NewRouter builds the API. Write routes require "Authorization: Bearer <apiToken>";
// when apiToken is empty, writes are rejected (fail closed).
func NewRouter(db *gorm.DB, apiToken string) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), limitBody(MaxBodyBytes), securityHeaders())
	_ = r.SetTrustedProxies(nil)

	h := product.NewHandler(db)
	api := r.Group("/api/products")
	api.GET("", h.Index)
	api.GET("/:id", validID(), h.Show)

	write := api.Group("", requireToken(apiToken))
	write.POST("", h.Create)
	write.PUT("/:id", validID(), h.Update)
	write.DELETE("/:id", validID(), h.Delete)

	return r
}

func requireToken(token string) gin.HandlerFunc {
	want := []byte("Bearer " + token)
	return func(c *gin.Context) {
		got := []byte(c.GetHeader("Authorization"))
		if token == "" || subtle.ConstantTimeCompare(got, want) != 1 {
			c.Header("WWW-Authenticate", "Bearer")
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Unauthorized."})
			return
		}
		c.Next()
	}
}

func validID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if id == "" || len(id) > 19 || strings.Trim(id, "0123456789") != "" {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": "Invalid id."})
			return
		}
		c.Next()
	}
}

func limitBody(n int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, n)
		c.Next()
	}
}

func securityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Cache-Control", "no-store")
		c.Next()
	}
}
