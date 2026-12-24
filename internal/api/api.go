package api

import (
	"bookmark-management/docs"
	"bookmark-management/internal/api/middleware"
	bookmarkhandler "bookmark-management/internal/handler/bookmark"
	healthcheckhandler "bookmark-management/internal/handler/healthcheck"
	urlshortenhandler "bookmark-management/internal/handler/url"
	bookmarkrepo "bookmark-management/internal/repository/bookmark"
	"bookmark-management/internal/repository/cache"
	healthcheckrepo "bookmark-management/internal/repository/healthcheck"
	"bookmark-management/internal/repository/ratelimit"
	urlshortenrepo "bookmark-management/internal/repository/url"
	bookmarkservice "bookmark-management/internal/service/bookmark"
	healthcheckservice "bookmark-management/internal/service/healthcheck"
	urlshortenservice "bookmark-management/internal/service/url"
	"github.com/thaiduong1705/common_pkgs/jwt"
	"github.com/thaiduong1705/common_pkgs/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"

	_ "bookmark-management/docs"
)

// Engine is the HTTP server of the application.
type Engine interface {
	Start() error
	ServeHTTP(http.ResponseWriter, *http.Request)
}

type engine struct {
	app  *gin.Engine
	cfg  *Config
	rdb  *redis.Client
	db   *gorm.DB
	jwtV jwt.Validator
}

// NewEngine builds the Engine and registers all routes.
func NewEngine(cfg *Config, rdb *redis.Client, db *gorm.DB, jwtV jwt.Validator) Engine {
	app := gin.Default()
	app.ContextWithFallback = true

	e := &engine{
		app:  app,
		cfg:  cfg,
		rdb:  rdb,
		db:   db,
		jwtV: jwtV,
	}
	e.initRoutes()

	return e
}

// Start runs the HTTP server on the configured port and blocks until it stops.
func (e *engine) Start() error {

	return e.app.Run(":" + e.cfg.Port)
}

// ServeHTTP lets the engine be used as an http.Handler, e.g. with httptest in tests.
func (e *engine) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	e.app.ServeHTTP(w, r)
}

func (e *engine) initRoutes() {
	rtRepo := ratelimit.NewRatelimitRepository(e.rdb)
	rtMid := middleware.NewRateLimit(rtRepo)
	authMid := middleware.NewAuthMiddleware(e.jwtV)

	strGenUtil := utils.NewStringGenerator()

	redisCacheRepo := cache.NewRedisCache(e.rdb)

	healthRepo := healthcheckrepo.NewRepository(e.rdb, e.db)
	healthService := healthcheckservice.NewService(e.cfg.ServiceName, e.cfg.InstanceId, healthRepo)
	healthHandler := healthcheckhandler.NewHandler(healthService)

	bookmarkRepo := bookmarkrepo.NewRepository(e.db)
	bookmarkService := bookmarkservice.NewService(bookmarkRepo, strGenUtil)
	bookmarkServiceCache := bookmarkservice.NewBookmarkCache(bookmarkService, redisCacheRepo)
	bookmarkHandler := bookmarkhandler.NewHandler(bookmarkServiceCache)

	urlShortenRepo := urlshortenrepo.NewRepository(e.rdb)
	urlShortenService := urlshortenservice.NewService(urlShortenRepo, bookmarkRepo, strGenUtil)
	urlShortenHandler := urlshortenhandler.NewHandler(urlShortenService)

	docs.SwaggerInfo.BasePath = e.cfg.BasePath
	e.app.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	e.app.GET("/health-check", healthHandler.Check)

	v1 := e.app.Group("/v1")
	{
		v1.GET("/links/shorten/:code", urlShortenHandler.RedirectUrl)
		v1.POST("/links/shorten", urlShortenHandler.CreateUrl)
	}

	privateV1 := e.app.Group("/v1", authMid.Auth(), rtMid.CheckRateLimit())
	{
		privateV1.POST("/bookmarks", bookmarkHandler.CreateBookmark)
		privateV1.GET("/bookmarks", bookmarkHandler.GetBookmarks)
		privateV1.PUT("/bookmarks/:id", bookmarkHandler.UpdateBookmark)
		privateV1.DELETE("/bookmarks/:id", bookmarkHandler.DeleteBookmark)
	}
}
