// Command myserviced is the example holistic service daemon. It exposes a small HTTP
// surface under /api/services/myservice/, validates the shared holistic session (a
// signed JWT in the h_access cookie) without any RPC to the holistic backend, and
// enforces the holistic rights standard. It runs unprivileged behind the holistic
// Caddy proxy; rename the module/package with `./service init <name>`.
package main

import (
	"context"
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"myservice/internal/api"
	"myservice/internal/auth"
	"myservice/internal/store"
)

func main() {
	listen := flag.String("listen", "127.0.0.1:8780", "address to listen on")
	flag.Parse()

	secret, err := auth.LoadSecret()
	if err != nil {
		log.Fatalf("myserviced: %v", err)
	}
	// Admin = membership in this group (the single Linux source of truth). The systemd
	// unit sets MYSERVICE_ADMIN_GROUP; the verifier defaults to "sudo" when it is empty.
	v := auth.NewVerifier(secret, os.Getenv("MYSERVICE_ADMIN_GROUP"))

	// The data pool: the single access point to the state this service owns. `service setup`
	// provisions the data dir and marks it writable in the unit (ReadWritePaths). Override the
	// location with MYSERVICE_DATA.
	dataRoot := getenv("MYSERVICE_DATA", "/var/lib/myservice")
	notes, err := store.Open(filepath.Join(dataRoot, "notes.json"))
	if err != nil {
		log.Fatalf("myserviced: open store: %v", err)
	}

	srv := &http.Server{
		Handler:           api.New(v, notes).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Bind synchronously so an "address in use" surfaces here, not in a goroutine.
	ln, err := net.Listen("tcp", *listen)
	if err != nil {
		log.Fatalf("myserviced: listen %s: %v", *listen, err)
	}
	go func() {
		log.Printf("myserviced listening on %s (data=%s)", *listen, dataRoot)
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Fatalf("myserviced: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	log.Print("myserviced stopped")
}

// getenv returns the value of key, or def when it is unset or empty.
func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
