package server

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"sabree/internal/shared/response"
	"sabree/internal/shared/validator"
)

type RouteRegistrar func(rg *gin.RouterGroup)

type Router struct {
	engine   *gin.Engine
	api      *gin.RouterGroup
	versions map[string]*gin.RouterGroup
}

func NewRouter(mode string) *Router {
	if mode != "" {
		gin.SetMode(mode)
	}

	validator.Init()

	engine := gin.New()
	engine.Use(gin.Recovery())

	engine.NoRoute(func(c *gin.Context) {
		response.Fail(c, http.StatusNotFound, "route not found", nil)
	})

	engine.NoMethod(func(c *gin.Context) {
		response.Fail(c, http.StatusMethodNotAllowed, "method not allowed", nil)
	})

	return &Router{
		engine:   engine,
		api:      engine.Group("/api"),
		versions: make(map[string]*gin.RouterGroup),
	}
}

func (r *Router) Engine() *gin.Engine {
	return r.engine
}

func (r *Router) Use(middlewares ...gin.HandlerFunc) {
	r.engine.Use(middlewares...)
}

func (r *Router) Version(version string, middlewares ...gin.HandlerFunc) *gin.RouterGroup {
	if rg, ok := r.versions[version]; ok {
		if len(middlewares) > 0 {
			rg.Use(middlewares...)
		}
		return rg
	}

	rg := r.api.Group("/" + version)
	if len(middlewares) > 0 {
		rg.Use(middlewares...)
	}
	r.versions[version] = rg
	return rg
}

func (r *Router) Register(version string, registrars ...RouteRegistrar) {
	rg := r.Version(version)
	for _, register := range registrars {
		register(rg)
	}
}

func (r *Router) V1(registrars ...RouteRegistrar) *gin.RouterGroup {
	rg := r.Version("v1")
	for _, register := range registrars {
		register(rg)
	}
	return rg
}

func (r *Router) V2(registrars ...RouteRegistrar) *gin.RouterGroup {
	rg := r.Version("v2")
	for _, register := range registrars {
		register(rg)
	}
	return rg
}

func Deprecate(sunset string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Deprecation", "true")
		if sunset != "" {
			c.Header("Sunset", sunset)
		}
		c.Next()
	}
}
