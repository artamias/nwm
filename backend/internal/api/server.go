// Package api exposes the REST API and serves the built frontend.
package api

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"nginx-whitelist-manager/internal/config"
	"nginx-whitelist-manager/internal/services"
)

const cookieName = "nwm_session"

type Server struct {
	cfg     *config.Config
	svc     *services.Services
	limiter *limiter
}

func New(cfg *config.Config, svc *services.Services) *Server {
	return &Server{cfg: cfg, svc: svc, limiter: &limiter{m: map[string]*attempt{}, max: 5, window: 10 * time.Minute}}
}

type authed func(w http.ResponseWriter, r *http.Request, sess *services.Session)

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, r *http.Request) { writeData(w, 200, "ok") })

	mux.HandleFunc("POST /api/auth/login", s.login)
	mux.HandleFunc("POST /api/auth/logout", s.protect(s.logout))
	mux.HandleFunc("GET /api/auth/me", s.protect(s.me))
	mux.HandleFunc("PUT /api/auth/password", s.protect(s.changePassword))

	mux.HandleFunc("GET /api/dashboard", s.protect(s.dashboard))
	mux.HandleFunc("GET /api/settings", s.protect(s.settings))

	mux.HandleFunc("GET /api/ips", s.protect(s.listIPs))
	mux.HandleFunc("POST /api/ips", s.protect(s.createIP))
	mux.HandleFunc("GET /api/ips/{id}", s.protect(s.getIP))
	mux.HandleFunc("PUT /api/ips/{id}", s.protect(s.updateIP))
	mux.HandleFunc("DELETE /api/ips/{id}", s.protect(s.deleteIP))

	mux.HandleFunc("GET /api/domains", s.protect(s.listDomains))
	mux.HandleFunc("POST /api/domains", s.protect(s.createDomain))
	mux.HandleFunc("PUT /api/domains/{id}", s.protect(s.updateDomain))
	mux.HandleFunc("DELETE /api/domains/{id}", s.protect(s.deleteDomain))

	mux.HandleFunc("GET /api/nginx/status", s.protect(s.nginxStatus))
	mux.HandleFunc("GET /api/nginx/preview", s.protect(s.nginxPreview))
	mux.HandleFunc("POST /api/nginx/apply", s.protect(s.nginxApply))
	mux.HandleFunc("GET /api/nginx/history", s.protect(s.nginxHistory))

	mux.HandleFunc("GET /api/audit-logs", s.protect(s.auditLogs))

	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) { writeError(w, 404, "not found") })
	mux.Handle("/", s.static())
	return recoverer(secureHeaders(logRequests(mux)))
}

// ---- auth middleware -------------------------------------------------------

func (s *Server) protect(h authed) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(cookieName)
		if err != nil || c.Value == "" {
			writeError(w, http.StatusUnauthorized, "authentication required")
			return
		}
		sess, err := s.svc.Auth.Lookup(c.Value)
		if err != nil {
			s.fail(w, err)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if !sameOrigin(r) {
				writeError(w, http.StatusForbidden, "cross-origin request rejected")
				return
			}
			if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-CSRF-Token")), []byte(sess.CSRFToken)) != 1 {
				writeError(w, http.StatusForbidden, "invalid CSRF token")
				return
			}
		}
		h(w, r, sess)
	}
}

func sameOrigin(r *http.Request) bool {
	o := r.Header.Get("Origin")
	if o == "" {
		return true
	}
	u, err := url.Parse(o)
	return err == nil && u.Host == r.Host
}

// ---- response helpers --------------------------------------------------------

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeData(w http.ResponseWriter, status int, data any) {
	writeJSON(w, status, map[string]any{"data": data})
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"message": msg}})
}

func (s *Server) fail(w http.ResponseWriter, err error) {
	var se *services.Error
	if errors.As(err, &se) {
		status := map[services.Kind]int{
			services.KindInvalid:      http.StatusBadRequest,
			services.KindNotFound:     http.StatusNotFound,
			services.KindConflict:     http.StatusConflict,
			services.KindUnauthorized: http.StatusUnauthorized,
			services.KindDeploy:       http.StatusUnprocessableEntity,
		}[se.Kind]
		writeError(w, status, se.Msg)
		return
	}
	log.Printf("internal error: %v", err)
	writeError(w, http.StatusInternalServerError, "internal server error")
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return false
	}
	return true
}

func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "invalid id")
		return 0, false
	}
	return id, true
}

// ---- middleware --------------------------------------------------------------

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) { w.status = code; w.ResponseWriter.WriteHeader(code) }

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(sw, r)
		if r.URL.Path != "/api/healthz" {
			log.Printf("%s %s %d %s", r.Method, r.URL.Path, sw.status, time.Since(start).Round(time.Millisecond))
		}
	})
}

func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic: %v", rec)
				writeError(w, http.StatusInternalServerError, "internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

// ---- static frontend -----------------------------------------------------------

func (s *Server) static() http.Handler {
	root := s.cfg.StaticDir
	files := http.FileServer(http.Dir(root))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := filepath.Join(root, filepath.Clean("/"+r.URL.Path))
		if st, err := os.Stat(p); err != nil || st.IsDir() {
			w.Header().Set("Cache-Control", "no-cache")
			http.ServeFile(w, r, filepath.Join(root, "index.html"))
			return
		}
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		files.ServeHTTP(w, r)
	})
}

// ---- login rate limiting ---------------------------------------------------------

type attempt struct {
	n     int
	first time.Time
}

type limiter struct {
	mu     sync.Mutex
	m      map[string]*attempt
	max    int
	window time.Duration
}

func (l *limiter) blocked(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	a := l.m[key]
	if a == nil {
		return false
	}
	if time.Since(a.first) > l.window {
		delete(l.m, key)
		return false
	}
	return a.n >= l.max
}

func (l *limiter) fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.m) > 1000 {
		for k, a := range l.m {
			if time.Since(a.first) > l.window {
				delete(l.m, k)
			}
		}
	}
	a := l.m[key]
	if a == nil || time.Since(a.first) > l.window {
		a = &attempt{first: time.Now()}
		l.m[key] = a
	}
	a.n++
}

func (l *limiter) reset(key string) {
	l.mu.Lock()
	delete(l.m, key)
	l.mu.Unlock()
}

// clientIP trusts X-Real-IP only when the request comes from the local reverse proxy.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		if real := net.ParseIP(strings.TrimSpace(r.Header.Get("X-Real-IP"))); real != nil {
			return real.String()
		}
	}
	return host
}
