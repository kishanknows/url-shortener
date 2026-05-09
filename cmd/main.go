package main

import (
	"context"
	"log"
	"net/http"
	"url-shortner/internal/cache"
	"url-shortner/internal/config"
	"url-shortner/internal/database"
	"url-shortner/internal/handlers"
	"url-shortner/internal/workers"

	"github.com/gin-gonic/gin"
)

var ctx = context.Background()

func main(){
	cfg := &config.Config{}
	if err := cfg.Load(); err != nil {
		log.Fatal("Failed to load config: ", err)
	}

	db, err := database.NewDatabase(cfg.GetDBString())

	if err != nil {
		log.Fatal("Failed to load DB: ", err)
	}

	defer db.DB.Close()

	rdb, err := cache.NewRedisClient(cfg.GetRedisOptions())

	if err != nil {
		log.Fatal("Failed to load Redis: ", err)
	}

	defer rdb.RDB.Close()

	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(gin.Logger())

	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "*")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "*")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	workers.StartClickSyncWorker(db, rdb)

	shortenHandler := handlers.NewShortenHandler(db, rdb)

	public := r.Group("/api/v1")
	{
		public.POST("/shorten", shortenHandler.Shorten)
	}

	r.GET("/:shortCode", shortenHandler.Redirect)

	serverAddr := cfg.Server.Host + ":" + cfg.Server.Port
	log.Printf("Server starting on %s", serverAddr)

	srv := &http.Server{
		Addr: serverAddr,
		Handler: r,
		ReadTimeout: cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatal("Server failed to start: ", err)
	}
}