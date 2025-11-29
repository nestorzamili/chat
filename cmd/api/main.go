package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/sfdaus/chat/config"
	httpHandler "github.com/sfdaus/chat/delivery/http"
	"github.com/sfdaus/chat/delivery/middleware"
	"github.com/sfdaus/chat/delivery/websocket"
	"github.com/sfdaus/chat/infrastructure/datastore"
	"github.com/sfdaus/chat/infrastructure/jwt"
	"github.com/sfdaus/chat/repository/pgsql"
	"github.com/sfdaus/chat/repository/redis"
	"github.com/sfdaus/chat/usecase"
)

func main() {
	cfg := config.LoadConfig()

	setupLogger(cfg.App.LoggerLevel)

	db, err := datastore.NewDatabase(cfg.Database.URL)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}
	defer db.Close()
	log.Info().Msg("Connected to database")

	redisClient, err := datastore.NewRedisClient(cfg.Cache.URL)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to Redis")
	}
	defer redisClient.Close()
	log.Info().Msg("Connected to Redis")

	conversationRepo := pgsql.NewConversationRepository(db)
	messageRepo := pgsql.NewMessageRepository(db)
	userRepo := pgsql.NewUserRepository(db)
	presenceRepo := redis.NewPresenceRepository(redisClient)
	pubSubRepo := redis.NewPubSubRepository(redisClient)

	jwtService := jwt.NewJWTService(cfg.JWT.SecretKey)

	conversationUsecase := usecase.NewConversationUsecase(
		conversationRepo,
		userRepo,
		presenceRepo,
		cfg.ContextTimeout,
	)
	messageUsecase := usecase.NewMessageUsecase(
		messageRepo,
		conversationRepo,
		cfg.ContextTimeout,
	)

	hub := websocket.NewHub(
		messageUsecase,
		conversationRepo,
		presenceRepo,
		pubSubRepo,
	)
	go hub.Run()

	e := echo.New()
	e.HideBanner = true
	e.HidePort = true

	middleware.SetupMiddleware(e)

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status":  "ok",
			"service": "chat",
		})
	})

	api := e.Group("/api/v1/chat")
	api.Use(middleware.AuthMiddleware(jwtService))

	conversationGroup := api.Group("/conversations")
	httpHandler.NewConversationHandler(conversationGroup, conversationUsecase)
	httpHandler.NewMessageHandler(conversationGroup, messageUsecase)

	httpHandler.NewWebSocketHandler(e, hub, jwtService)

	go func() {
		addr := ":" + cfg.App.Port
		log.Info().Str("port", cfg.App.Port).Msg("Starting server")
		if err := e.Start(addr); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("Failed to start server")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := e.Shutdown(ctx); err != nil {
		log.Fatal().Err(err).Msg("Server forced to shutdown")
	}

	log.Info().Msg("Server exited properly")
}

func setupLogger(level string) {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		loc = time.UTC
		fmt.Printf("Warning: Failed to load timezone Asia/Jakarta, using UTC: %v\n", err)
	}

	zerolog.TimestampFunc = func() time.Time {
		return time.Now().In(loc)
	}
	zerolog.TimeFieldFormat = "2006-01-02 15:04:05"

	switch level {
	case "debug":
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	case "info":
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
	case "warn":
		zerolog.SetGlobalLevel(zerolog.WarnLevel)
	case "error":
		zerolog.SetGlobalLevel(zerolog.ErrorLevel)
	default:
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
	}

	log.Logger = zerolog.New(os.Stdout).With().Timestamp().Logger()
}
