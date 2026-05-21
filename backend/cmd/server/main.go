package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"

	"bbs/internal/app"
	"bbs/internal/audit"
	"bbs/internal/auth"
	"bbs/internal/config"
	"bbs/internal/db"
	"bbs/internal/events"
	"bbs/internal/handlers"
	bbslog "bbs/internal/log"
	"bbs/internal/repos"
	"bbs/internal/services"
)

func main() {
	migrateOnly := flag.Bool("migrate-only", false, "run migrations then exit")
	flag.Parse()

	cfg := config.Load()
	logger := bbslog.New(cfg.LogLevel)
	slog.SetDefault(logger)

	conn, err := db.Open(cfg.DBDSN)
	if err != nil {
		logger.Error("db open failed", slog.Any("err", err))
		return
	}
	defer conn.Close()

	if err := db.Migrate(conn, "migrations"); err != nil {
		logger.Error("migrate failed", slog.Any("err", err))
		return
	}
	logger.Info("migrate ok")
	if *migrateOnly {
		return
	}

	// repos
	userRepo := repos.NewUserRepo(conn)
	tokenRepo := repos.NewRefreshTokenRepo(conn)
	boardRepo := repos.NewBoardRepo(conn)
	threadRepo := repos.NewThreadRepo(conn)
	postRepo := repos.NewPostRepo(conn)
	tagRepo := repos.NewTagRepo(conn)
	notifRepo := repos.NewNotificationRepo(conn)

	// core
	jwtSvc := auth.NewJWT(cfg.JWTSecret, cfg.AccessTokenTTL, cfg.RefreshTokenTTL)
	auditSvc := audit.New(conn)
	bus := events.New(logger)

	// services(注意:注入顺序 — notif 在 thread / post 之前)
	notifSvc := services.NewNotification(notifRepo, userRepo, auditSvc, bus, logger)
	authSvc := services.NewAuth(userRepo, tokenRepo, jwtSvc, auditSvc, bus, logger)
	userSvc := services.NewUser(userRepo, tokenRepo, threadRepo, auditSvc, bus, logger)
	boardSvc := services.NewBoard(boardRepo, userRepo, auditSvc, bus, logger)
	tagSvc := services.NewTag(tagRepo, threadRepo, userRepo, auditSvc, bus, logger)
	threadSvc := services.NewThread(threadRepo, postRepo, boardRepo, tagRepo, userRepo, notifSvc, auditSvc, bus, logger)
	postSvc := services.NewPost(postRepo, threadRepo, userRepo, notifSvc, auditSvc, bus, logger)

	// handlers + mw
	h := handlers.New(authSvc, userSvc, boardSvc, threadSvc, postSvc, tagSvc, notifSvc)
	mw := handlers.NewMiddleware(jwtSvc, userRepo)

	r := chi.NewRouter()
	app.MountRoutes(r, h, mw)

	srv := &http.Server{
		Addr:         cfg.HTTPAddr,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	go func() {
		logger.Info("server starting", slog.String("addr", cfg.HTTPAddr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("listen failed", slog.Any("err", err))
		}
	}()
	<-ctx.Done()
	logger.Info("shutting down")
	shutdownCtx, c := context.WithTimeout(context.Background(), 5*time.Second)
	defer c()
	_ = srv.Shutdown(shutdownCtx)
}
