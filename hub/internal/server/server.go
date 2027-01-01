// Package server provides the web interface and its API.
package server

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"time"

	"github.com/hexmasternl/lasertheft/hub/internal/game"
)

const (
	keepAlive    = 15 * time.Second
	writeTimeout = 10 * time.Second
	maxBody      = 4 << 10
)

// New returns the handler for the API and the web files.
func New(hub *game.Hub, files fs.FS) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/events", func(w http.ResponseWriter, r *http.Request) { stream(hub, w, r) })

	action := func(pattern string, f func(r *http.Request) error) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			if err := f(r); err != nil {
				writeError(w, err)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		})
	}
	action("POST /api/arm", func(*http.Request) error { return hub.Arm() })
	action("POST /api/disarm", func(*http.Request) error { hub.Disarm(); return nil })
	action("POST /api/alarm", func(*http.Request) error { hub.SoundAlarm(); return nil })
	action("DELETE /api/alarm", func(*http.Request) error { hub.ResetAlarm(); return nil })
	action("POST /api/turrets/{id}/calibrate", func(r *http.Request) error { return hub.Calibrate(r.PathValue("id")) })
	action("DELETE /api/turrets/{id}", func(r *http.Request) error { return hub.Remove(r.PathValue("id")) })
	action("PUT /api/turrets/{id}", func(r *http.Request) error {
		var s game.Settings
		if err := json.NewDecoder(http.MaxBytesReader(nil, r.Body, maxBody)).Decode(&s); err != nil {
			return game.ValidationError("invalid request")
		}
		return hub.Update(r.PathValue("id"), s)
	})
	mux.HandleFunc("/api/", http.NotFound)

	static := http.FileServerFS(files)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if _, err := fs.Stat(files, "index.html"); err != nil {
			http.Error(w, "The web interface was not built. Run 'npm run build' in hub/web and rebuild the hub.", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		static.ServeHTTP(w, r)
	})

	// Other websites must not be able to control the hub through a visitor's browser.
	return http.NewCrossOriginProtection().Handler(mux)
}

// stream sends the full state as a server-sent event, now and after every change.
func stream(hub *game.Hub, w http.ResponseWriter, r *http.Request) {
	changes, unsubscribe := hub.Subscribe()
	defer unsubscribe()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	rc := http.NewResponseController(w)
	ticker := time.NewTicker(keepAlive)
	defer ticker.Stop()

	for {
		// Sending the state as keep-alive also lets the browser notice a dead connection.
		data, err := json.Marshal(hub.Snapshot())
		if err != nil {
			slog.Error("could not encode state", "error", err)
			return
		}
		rc.SetWriteDeadline(time.Now().Add(writeTimeout))
		if _, err := w.Write([]byte("data: " + string(data) + "\n\n")); err != nil {
			return
		}
		if err := rc.Flush(); err != nil {
			return
		}
		select {
		case <-r.Context().Done():
			return
		case <-changes:
		case <-ticker.C:
		}
	}
}

func writeError(w http.ResponseWriter, err error) {
	var invalid game.ValidationError
	status, message := http.StatusInternalServerError, "the hub could not complete the request"
	switch {
	case errors.As(err, &invalid):
		status, message = http.StatusBadRequest, err.Error()
	case errors.Is(err, game.ErrNotFound):
		status, message = http.StatusNotFound, err.Error()
	case errors.Is(err, game.ErrNotReady):
		status, message = http.StatusConflict, err.Error()
	default:
		slog.Error("request failed", "error", err)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}
