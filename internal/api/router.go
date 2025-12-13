package api

import (
	"github.com/akshaym-5/go-url-shortener/internal/api/handlers"
	"github.com/akshaym-5/go-url-shortener/internal/shortener"
	"github.com/gin-gonic/gin"
)

func NewRouter(ratelimit_middleware gin.HandlerFunc, services ...interface{}) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	g := gin.New()
	g.Use(gin.Recovery())
	g.Use(gin.Logger())
	v1 := g.Group("/api/v1")

	for _, svc := range services {
		switch s := svc.(type) {
		case *shortener.Service:
			h := handlers.NewHandler(s)
			g.GET("/:id", h.Redirect)
			v1.POST("/shorten", ratelimit_middleware, h.CreateShortURL)
			v1.DELETE("/shorten/:id", ratelimit_middleware, h.DeleteShortURL)
		}
	}
	return g
}
