package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	red "github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	feature1 "github.com/RatchagridMek/go_template/app/feature_1"
	"github.com/RatchagridMek/go_template/config"
	"github.com/RatchagridMek/go_template/database"
	"github.com/RatchagridMek/go_template/redis"
	"github.com/RatchagridMek/go_template/util"
)

var dbPool *gorm.DB
var redisClient red.UniversalClient

func main() {
	cfg := config.C(config.Env)

	// Initialize database connection
	dbPool = database.NewPostgresDB(database.PostgresUrl())

	// Initialize redis connection
	redisClient = redis.New(cfg.Redis.Host, cfg.Redis.Port, cfg.Redis.Password, cfg.Redis.DB)

	r, stop := router()
	defer stop()

	srv := &http.Server{
		Addr:              ":" + cfg.Server.Port,
		Handler:           r,
		ReadHeaderTimeout: util.ServerReadHeaderTimeout,
		ReadTimeout:       util.ServerReadTimeout,
		WriteTimeout:      util.ServerWriteTimeout,
		MaxHeaderBytes:    1 << 20,
	}

	go gracefully(srv)

	slog.Info("run at :" + cfg.Server.Port)
	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		slog.Error("HTTP server ListenAndServe:" + err.Error())
		return
	}

	slog.Info("bye")
}

func router() (*gin.Engine, func()) {
	r := gin.New()
	r.Use(gin.Recovery())

	if config.IsLocalEnv() {
		r.Use(gin.Logger())
	}

	// health check handler
	{
		r.GET("/health", liveness())
		r.GET("/metrics", metrics())
		r.GET("/readiness", readiness())
	}

	r.Use(
		securityHeaders,
		handlerTimeoutMiddleware,
		// accessControl,
	)

	// add more handler here below. advice: use group using {} for better readability
	featureGroup := r.Group("/feature")
	{
		featureStorage := feature1.NewFeatureStorage(dbPool)
		featureCache := feature1.NewFeatureCache(redisClient)
		featureService := feature1.NewFeatureService(featureStorage, featureCache)
		featureHandler := feature1.NewFeatureHandler(featureService)
		featureGroup.POST("/do_something", featureHandler.DoSomething)
	}

	return r, func() {
		sqlDB, err := dbPool.DB()
		if err != nil {
			slog.Error("failed to get generic database object", "error", err)
		}
		sqlDB.Close()

		if redisClient != nil {
			redisClient.Close()
		}
	}
}

func gracefully(srv *http.Server) {
	{
		ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
		defer cancel()
		<-ctx.Done()
	}

	d := time.Duration(util.GracefulShutdownDuration)
	slog.Info(fmt.Sprintf("shutting down in %d ...\n", d))
	// We received an interrupt signal, shut down.
	ctx, cancel := context.WithTimeout(context.Background(), d)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		// Error from closing listeners, or context timeout:
		slog.Info("HTTP server Shutdown: " + err.Error())
	}
}

func handlerTimeoutMiddleware(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), util.HandlerTimeout)
	defer cancel()
	c.Request = c.Request.WithContext(ctx)
	c.Next()
}

func securityHeaders(c *gin.Context) {
	c.Header("X-Frame-Options", "DENY")
	c.Header("Content-Security-Policy", "default-src 'self'; connect-src *; font-src *; script-src-elem * 'unsafe-inline'; img-src * data:; style-src * 'unsafe-inline';")
	c.Header("X-XSS-Protection", "1; mode=block")
	c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains; preload")
	c.Header("Referrer-Policy", "strict-origin")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Permissions-Policy", "geolocation=(),midi=(),sync-xhr=(),microphone=(),camera=(),magnetometer=(),gyroscope=(),fullscreen=(self),payment=()")
	c.Next()
}

func liveness() func(c *gin.Context) {
	h, err := os.Hostname()
	if err != nil {
		h = fmt.Sprintf("unknown host err: %s", err.Error())
	}
	// Initialize database connection
	db := database.NewPostgresDB(database.PostgresUrl())

	return func(c *gin.Context) {
		// Check Postgres health
		if !database.IsDatabaseReady(db) {
			slog.Error("postgres health check failed")
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status":   "unhealthy",
				"hostname": h,
				"message":  "postgres connection failed",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":   "healthy",
			"hostname": h,
		})
	}
}

func readiness() gin.HandlerFunc {
	// when the server go to ListenAndServe it means everything is ready to serve
	// no need and checking such as db checking again

	return func(c *gin.Context) {
		c.Status(http.StatusOK)
	}
}

func metrics() func(c *gin.Context) {
	return func(c *gin.Context) {
		var mem runtime.MemStats
		runtime.ReadMemStats(&mem)
		c.JSON(http.StatusOK, gin.H{
			"memory": gin.H{
				"alloc":        toMB(mem.Alloc),
				"totalAlloc":   toMB(mem.TotalAlloc),
				"sysAlloc":     toMB(mem.Sys),
				"heapInuse":    toMB(mem.HeapInuse),
				"heapIdle":     toMB(mem.HeapIdle),
				"heapReleased": toMB(mem.HeapReleased),
				"stackInuse":   toMB(mem.StackInuse),
				"stackSys":     toMB(mem.StackSys),
			},
		})
	}
}

type Size uint64

const (
	Byte Size = 1 << (10 * iota)
	KB
	MB
)

func megabytes(b uint64) float64 {
	return float64(b) / float64(MB)
}

func toMB(b uint64) string {
	return fmt.Sprintf("%.2f MB", megabytes(b))
}
