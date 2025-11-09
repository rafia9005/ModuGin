package server

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ModuGin/internal/pkg/logger"
)

type IServer interface {
	Run()
	RunWithSSL()
}

type ServerContext struct {
	Handler http.Handler
	Host    string

	CertFile interface{}
	KeyFile  interface{}

	Timeout      time.Duration
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration

	Logger *logger.Logger // Add logger field
}

func NewServer(s ServerContext) IServer {
	return ServerContext{
		Host:         s.Host,
		CertFile:     s.CertFile,
		KeyFile:      s.KeyFile,
		Timeout:      s.Timeout,
		ReadTimeout:  s.ReadTimeout,
		WriteTimeout: s.WriteTimeout,
		IdleTimeout:  s.IdleTimeout,
	}
}

func (s ServerContext) Run() {
	var runChan = make(chan os.Signal, 1)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		s.Timeout,
	)
	defer cancel()

	server := &http.Server{
		Addr:         s.Host,
		Handler:      s.Handler,
		ReadTimeout:  s.Timeout * time.Second,
		WriteTimeout: s.WriteTimeout * time.Second,
		IdleTimeout:  s.IdleTimeout * time.Second,
	}

	if s.Logger != nil {
		s.Logger.Info("ModuGin server starting", "host", s.Host)
	} else {
		fmt.Println("ModuGin server starting on", s.Host)
	}

	signal.Notify(runChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		if err := server.ListenAndServe(); err != nil {
			if err != http.ErrServerClosed {
				if s.Logger != nil {
					s.Logger.Fatal("Server failed to start", "error", err)
				} else {
					fmt.Printf("Server failed to start due to err: %v\n", err)
					os.Exit(1)
				}
			}
		}
	}()

	interrupt := <-runChan

	if s.Logger != nil {
		s.Logger.Info("Server is shutting down", "signal", interrupt)
	} else {
		fmt.Printf("Server is shutting down due to %+v\n", interrupt)
	}

	if err := server.Shutdown(ctx); err != nil {
		if s.Logger != nil {
			s.Logger.Error("Server was unable to gracefully shutdown", "error", err)
		} else {
			fmt.Printf("Server was unable to gracefully shutdown due to err: %+v\n", err)
			os.Exit(1)
		}
	}
}

func (s ServerContext) RunWithSSL() {

}
