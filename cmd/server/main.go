package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"workshop-wizard-demo/internal/httpapi"
	"workshop-wizard-demo/internal/runstate"
	"workshop-wizard-demo/internal/wizard"
)

const defaultFeedbackURL = "https://example.com/workshop-wizard-feedback"

func main() {
	addr := flag.String("addr", ":8180", "HTTP listen address")
	wizardPath := flag.String("wizard", "content/workshop.md", "wizard Markdown file")
	webDir := flag.String("web", "web/dist", "built frontend directory")
	feedbackURL := flag.String("feedback-url", envOr("FEEDBACK_URL", defaultFeedbackURL), "external feedback form URL")
	flag.Parse()

	source, err := os.ReadFile(*wizardPath)
	if err != nil {
		log.Fatalf("read wizard definition: %v", err)
	}
	document, err := wizard.Parse(string(source))
	if err != nil {
		log.Fatalf("parse wizard definition: %v", err)
	}

	if _, err := os.Stat(filepath.Join(*webDir, "index.html")); err != nil {
		log.Fatalf("frontend is not built: run `cd web && npm run build`: %v", err)
	}

	store := runstate.NewStore(document)
	api := httpapi.New(document, store, *feedbackURL)
	mux := http.NewServeMux()
	mux.Handle("/api/", api)
	mux.Handle("/", staticHandler(*webDir))

	server := &http.Server{
		Addr:              *addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	stopContext, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-stopContext.Done()
		shutdownContext, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownContext); err != nil {
			log.Printf("shutdown server: %v", err)
		}
	}()

	log.Printf("講習会ウィザードを %s で起動しました（%dページ）", serverURL(*addr), len(document.Pages))
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("serve: %v", err)
	}
}

func staticHandler(webDir string) http.Handler {
	fileServer := http.FileServer(http.Dir(webDir))
	indexPath := filepath.Join(webDir, "index.html")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", http.MethodGet+", "+http.MethodHead)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		if r.URL.Path == "/" {
			http.ServeFile(w, r, indexPath)
			return
		}

		requested := filepath.Join(webDir, filepath.FromSlash(strings.TrimPrefix(r.URL.Path, "/")))
		if withinDirectory(webDir, requested) {
			if info, err := os.Stat(requested); err == nil && !info.IsDir() {
				fileServer.ServeHTTP(w, r)
				return
			}
		}

		// The UI does not currently use routes, but this keeps reloads working if
		// a client-side route is added during the demo.
		if filepath.Ext(r.URL.Path) == "" {
			http.ServeFile(w, r, indexPath)
			return
		}
		http.NotFound(w, r)
	})
}

func withinDirectory(root, path string) bool {
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func serverURL(addr string) string {
	if strings.HasPrefix(addr, ":") {
		return "http://localhost" + addr
	}
	return fmt.Sprintf("http://%s", addr)
}
