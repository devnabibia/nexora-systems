package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/devnabibia/nexora-systems/backend/internal/httpapi"
	"github.com/devnabibia/nexora-systems/backend/internal/storage"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout,nil))
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" { port = "8080" }

	var leadStore *storage.Postgres
	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL != "" {
		startupCtx,cancel := context.WithTimeout(context.Background(),15*time.Second)
		opened,err := storage.OpenPostgres(startupCtx,databaseURL)
		cancel()
		if err != nil { logger.Error("lead database initialization failed","error",err); os.Exit(1) }
		leadStore = opened
		defer leadStore.Close()
		logger.Info("lead database connected")
	} else {
		logger.Warn("DATABASE_URL is not configured; enquiries cannot be persisted")
	}
	adminToken := strings.TrimSpace(os.Getenv("ADMIN_API_TOKEN"))
	if leadStore != nil && adminToken == "" {
		logger.Warn("ADMIN_API_TOKEN is not configured; admin endpoints remain disabled")
	} else if adminToken != "" && len([]byte(adminToken)) < 32 {
		logger.Warn("ADMIN_API_TOKEN is shorter than the recommended 32 bytes; replace it with a randomly generated secret")
	}

	origins := strings.Split(os.Getenv("CORS_ALLOWED_ORIGINS"),",")
	handler := httpapi.NewHandlerWithLeadManagement(logger,origins,leadStore,adminToken)
	server := &http.Server{
		Addr: ":"+port, Handler: handler,
		ReadHeaderTimeout:5*time.Second, ReadTimeout:10*time.Second,
		WriteTimeout:15*time.Second, IdleTimeout:60*time.Second,
	}
	ctx,stop := signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM)
	defer stop()
	go func() {
		logger.Info("Nabibia API starting","port",port)
		if err:=server.ListenAndServe(); err!=nil && !errors.Is(err,http.ErrServerClosed) {
			logger.Error("API server failed","error",err)
			stop()
		}
	}()
	<-ctx.Done()
	shutdownCtx,cancel := context.WithTimeout(context.Background(),10*time.Second)
	defer cancel()
	if err:=server.Shutdown(shutdownCtx); err!=nil { logger.Error("graceful shutdown failed","error",err) }
	logger.Info("Nabibia API stopped")
}
