package httpapi

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"newgame/server/internal/game"
)

// Handler 负责路由、CORS 和日志。
type Handler struct {
	store *game.Store
	mux   *http.ServeMux
}

func NewHandler(store *game.Store) http.Handler {
	h := &Handler{store: store, mux: http.NewServeMux()}
	h.routes()
	return h.withCORS(h.withLogger(h.mux))
}

func (h *Handler) routes() {
	h.mux.HandleFunc("/api/health", h.health)
	h.mux.HandleFunc("/api/game/state", h.state)
	h.mux.HandleFunc("/api/game/click", h.click)
	h.mux.HandleFunc("/api/game/reset", h.reset)
	h.mux.HandleFunc("/api/scores", h.scores)
	h.mux.HandleFunc("/", h.static)
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
		"time":   time.Now().UTC().Format(time.RFC3339),
	})
}

func (h *Handler) state(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	writeJSON(w, http.StatusOK, h.store.State())
}

func (h *Handler) click(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	writeJSON(w, http.StatusOK, h.store.Click())
}

func (h *Handler) reset(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	writeJSON(w, http.StatusOK, h.store.Reset())
}

func (h *Handler) scores(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		limit := 10
		if raw := r.URL.Query().Get("limit"); raw != "" {
			if n, err := strconv.Atoi(raw); err == nil && n > 0 {
				limit = n
			}
		}
		writeJSON(w, http.StatusOK, h.store.TopScores(limit))

	case http.MethodPost:
		var req struct {
			Name  string `json:"name"`
			Score int    `json:"score"`
		}
		if !readJSON(w, r, &req) {
			return
		}
		if req.Score < 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "score must be >= 0"})
			return
		}
		writeJSON(w, http.StatusCreated, h.store.AddScore(req.Name, req.Score))

	default:
		methodNotAllowed(w)
	}
}

// static 在构建前端后由同一个服务托管页面；未构建时给出提示。
func (h *Handler) static(w http.ResponseWriter, r *http.Request) {
	dist := os.Getenv("WEB_DIST")
	if dist == "" {
		dist = "../web/dist"
	}

	rel := strings.TrimPrefix(filepath.Clean(r.URL.Path), "/")
	if rel == "." || rel == "" {
		rel = "index.html"
	}
	if strings.HasPrefix(rel, "..") {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}

	path := filepath.Join(dist, rel)
	if info, err := os.Stat(path); err == nil && !info.IsDir() {
		http.ServeFile(w, r, path)
		return
	}

	index := filepath.Join(dist, "index.html")
	if _, err := os.Stat(index); err == nil {
		http.ServeFile(w, r, index)
		return
	}
	writeJSON(w, http.StatusNotFound, map[string]string{
		"error": "frontend not built: run 'npm run build' in web/",
	})
}

func (h *Handler) withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (h *Handler) withLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode response: %v", err)
	}
}

func readJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON: " + err.Error()})
		return false
	}
	return true
}

func methodNotAllowed(w http.ResponseWriter) {
	writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
}
