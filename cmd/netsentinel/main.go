package main

import (
	"context"
	"log"
	"net/http"
	"net/internal/handlers"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

func newServer() *http.Server {
	r := gin.Default()
	r.GET("/health", handlers.Health())
	return &http.Server{
		Addr:    ":9091",
		Handler: r,
	}
}

func main() {
	run()
}

func run() {
	errChan := make(chan error, 1)
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	server := newServer()
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errChan <- err
			return
		}
	}()
	select {
	case <-sigChan:
		ctx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			log.Printf("ошибка при закрытии сервера: %v", err)
		} else {
			log.Print("сервер корректно остановлен")
		}
	case v := <-errChan:
		log.Fatalf("error: %v", v)
	}

}
