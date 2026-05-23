package main

import (
	"context"

	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/desap0/OrgStructureApi/internal/app"
	"go.uber.org/zap"
)

const shutdownTimeout = 30 * time.Second

func main() {
	application, err := app.New()
	if err != nil {
		panic(err)
	}
	defer application.Close()

	serverErrors := make(chan error, 1)

	go func() {
		serverErrors <- application.Run()
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	select {
		case err := <-serverErrors:
			if err != nil {
				application.Logger.Fatal("Server error", zap.Error(err))
			}

		case signalValue := <-stop:
			application.Logger.Info(
				"Shutdown signal received",
				zap.String("signal", signalValue.String()),
			)

			ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
			defer cancel()

			if err := application.Shutdown(ctx); err != nil {
				application.Logger.Fatal("Shutdown error", zap.Error(err))
			}
	}
}