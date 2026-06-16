package main

import (
	"backend/internal/models"
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type application struct {
	config *config
	models models.Models
	db     *pgxpool.Pool
}

// func (app *application) run(r http.Handler) error {
// 	srv := &http.Server{
// 		Addr:         app.config.Addr,
// 		Handler:      r,
// 		WriteTimeout: time.Second * 30,
// 		ReadTimeout:  time.Second * 10,
// 		IdleTimeout:  time.Minute,
// 	}
// 	log.Printf("Server is running at %s", app.config.Addr)
// 	return srv.ListenAndServe()
// }

func (app *application) run(r http.Handler) error {
	srv := &http.Server{
		Addr:         app.config.Addr,
		Handler:      r,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Minute,
	}

	signalCh := make(chan os.Signal, 1)
	signal.Notify(signalCh, os.Interrupt, syscall.SIGTERM)

	errorCh := make(chan error, 1)

	go func() {
		log.Printf("Server is running at %s", app.config.Addr)
		errorCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errorCh:
		return err

	case sig := <-signalCh:
		log.Printf("Shutdown signal recieved: %v", sig)

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		err := srv.Shutdown(ctx)
		if err != nil {
			log.Printf("[X] graceful shutdown failed: %v", err)
			return err
		}

		app.db.Close()

		log.Println("server closed gracefully")
	}

	return nil
}
