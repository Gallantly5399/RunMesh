package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/Gallantly5399/runmesh/internal/api"
	"github.com/Gallantly5399/runmesh/internal/executor/local"
	"github.com/Gallantly5399/runmesh/internal/scheduler"
	"github.com/Gallantly5399/runmesh/internal/store"
)

func main() {
	port := flag.Int("port", 8080, "localhost HTTP port")
	python := flag.String("python", "python3", "Python binary used by the local runner")
	flag.Parse()

	memStore := store.NewMemoryStore()
	localRunner := local.New("local", *python)
	sched := scheduler.New(memStore, localRunner)
	srv := &http.Server{
		Handler:           api.NewServer(memStore, sched).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	addr := net.JoinHostPort("127.0.0.1", fmt.Sprint(*port))
	ln, err := net.Listen("tcp4", addr)
	if err != nil {
		log.Fatalf("listen %s: %v", addr, err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var wg sync.WaitGroup
	wg.Go(func() { sched.Start(ctx) })

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("http shutdown: %v", err)
		}
	}()

	log.Printf("RunMesh listening on http://%s", ln.Addr())
	if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("http serve: %v", err)
	}

	stop()
	wg.Wait()
	log.Print("RunMesh stopped cleanly")
}
