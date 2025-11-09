package server

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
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

	fmt.Println(`
	ModuGin
	`)

	log.Printf("Server Running on : %v", s.Host)

	signal.Notify(runChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		if err := server.ListenAndServe(); err != nil {
			if err != http.ErrServerClosed {
				log.Fatalf("Server failed to start due to err: %v", err)
			}
		}
	}()

	interrupt := <-runChan

	log.Fatalf("Server is shutting down due to %+v\n", interrupt)

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server was unable to gracefully shutdown due to err: %+v", err)
	}
}

func (s ServerContext) RunWithSSL() {

}
