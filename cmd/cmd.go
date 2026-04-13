package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/khalt00/golang-shortener/db"
	"github.com/khalt00/golang-shortener/internal/handler"
	"github.com/khalt00/golang-shortener/internal/repository"
	"github.com/khalt00/golang-shortener/internal/service"
	"github.com/khalt00/golang-shortener/pkg/cache"
	"github.com/khalt00/golang-shortener/pkg/config"
	"github.com/khalt00/golang-shortener/pkg/logger"
)

func Execute() error {
	cfg, err := config.Load("config.yaml")
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	rawConfig, _ := json.Marshal(cfg)

	fmt.Println("Starting Golang Shortener...", string(rawConfig))

	log := logger.New(cfg.AppEnv)

	if err = os.MkdirAll("db", 0o755); err != nil {
		return fmt.Errorf("create db dir: %w", err)
	}

	database, err := db.Open(cfg.Database.Path)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer database.Close()

	if err = db.RunMigrations(database, "migrations"); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}
	log.Info("migrations applied")

	c := cache.New(
		time.Duration(cfg.Cache.DefaultExpiration)*time.Minute,
		time.Duration(cfg.Cache.CleanupInterval)*time.Minute,
	)

	repo := repository.NewShortlinkRepository(database)
	svc := service.NewShortlinkService(repo, c, cfg.Server.BaseURL, log)
	h := handler.NewShortlinkHandler(svc, log)

	if cfg.AppEnv != "dev" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(ginLogger(log))

	h.RegisterRoutes(r)

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	addr := ":" + cfg.Server.Port
	srv := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Info("server starting", "addr", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	<-quit
	log.Info("shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return srv.Shutdown(ctx)
}

func ginLogger(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		log.Info("request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"latency", time.Since(start).String(),
			"ip", c.ClientIP(),
		)
	}
}
