package app

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/akshaym-5/go-url-shortener/internal/api"
	"github.com/akshaym-5/go-url-shortener/internal/api/middleware"
	"github.com/akshaym-5/go-url-shortener/internal/config"
	"github.com/akshaym-5/go-url-shortener/internal/shortener"
	"github.com/akshaym-5/go-url-shortener/pkg/logger"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"
)

type App struct {
	config *config.Config
	Log    *logger.Logger
	*Server
}

func Initialize() (*App, error) {
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Failed to load env config: %s\n", err.Error())
		return nil, err
	}

	// Init logger
	log := logger.New(cfg.LogLevel)

	// Postgres database connection establishment
	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		log.Error().Err(err).Msg("Failed to establish postgres db connection.")
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Checking Postgres database connection
	if err := db.PingContext(ctx); err != nil {
		log.Error().Err(err).Msg("Failed to ping postgres db.")
		return nil, err
	}

	// Creating the table if not exists
	if _, err := db.Exec("CREATE TABLE IF NOT EXISTS urls (id SERIAL PRIMARY KEY, short_id VARCHAR(10) UNIQUE NOT NULL, original_url TEXT NOT NULL, is_deleted BOOLEAN DEFAULT FALSE, created_at TIMESTAMP DEFAULT NOW());"); err != nil {
		log.Error().Err(err).Msg("Failed to create urls table.")
		return nil, err
	}

	// Redis connection establishment
	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Error().Err(err).Msg("Failed to connect redis db.")
		return nil, err
	}

	// New repository
	repo := shortener.NewRepo(db, rdb)
	// Shortener service
	shortenerSvc := shortener.NewService(repo, cfg.BaseURL, log)
	rate_middleware := middleware.RateLimit(rdb, cfg.RateLimit)
	g := api.NewRouter(rate_middleware, shortenerSvc)
	myserver := NewServer(g, cfg.Port)

	app := &App{
		config: cfg,
		Log:    log,
		Server: myserver,
	}
	return app, nil
}
