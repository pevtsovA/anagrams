package main

import (
	"anagrams/pkg/api"
	"anagrams/pkg/server"
	"context"
	"flag"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	log "github.com/sirupsen/logrus"
)

func main() {
	port := flag.String("port", "8080", "Listen server port")
	flag.Parse()

	h := api.InitRoutes()

	srv := server.NewHTTPServer(h, *port)
	srvCtx, srvStopCtx := context.WithCancel(context.Background())

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)

	go func() {
		<-sig
		shutdownCtx, shutdownStopCtx := context.WithTimeout(srvCtx, 30*time.Second)

		go func() {
			defer shutdownStopCtx()
			<-shutdownCtx.Done()
			if shutdownCtx.Err() == context.DeadlineExceeded {
				log.Fatal("graceful shutdown timed out.. forcing exit.")
			}
		}()

		log.Info("server shutting down")
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Fatal("server shutting down: ", err.Error())
		}

		srvStopCtx()
	}()

	log.Info("listening localhost:", *port)
	if err := http.ListenAndServe(":"+*port, h); err != http.ErrServerClosed {
		log.Fatalf("ListenAndServe error: %v", err)
	}

	<-srvCtx.Done()
}
