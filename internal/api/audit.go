package api

import (
	"context"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

type ctxKey string

const ctxUser ctxKey = "user"

type LogEntry struct {
	Time       time.Time `json:"time"`
	User       string    `json:"user"`
	Method     string    `json:"method"`
	Path       string    `json:"path"`
	Status     int       `json:"status"`
	DurationMs int64     `json:"durationMs"`
	IP         string    `json:"ip,omitempty"`
	Bytes      int64     `json:"bytes,omitempty"`
	Error      string    `json:"error,omitempty"`
}

type ringLog struct {
	mu   sync.Mutex
	cap  int
	buf  []LogEntry
	idx  int
	full bool
}

func newRingLog(capacity int) *ringLog {
	if capacity <= 0 {
		capacity = 200
	}
	return &ringLog{cap: capacity, buf: make([]LogEntry, capacity)}
}

func (r *ringLog) Add(e LogEntry) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.buf[r.idx] = e
	r.idx++
	if r.idx >= r.cap {
		r.idx = 0
		r.full = true
	}
}

// List returns newest -> oldest (up to limit).
func (r *ringLog) List(limit int) []LogEntry {
	r.mu.Lock()
	defer r.mu.Unlock()

	max := r.idx
	if r.full {
		max = r.cap
	}
	if limit <= 0 || limit > max {
		limit = max
	}

	res := make([]LogEntry, 0, limit)
	if max == 0 {
		return res
	}
	for i := 0; i < limit; i++ {
		pos := r.idx - 1 - i
		for pos < 0 {
			pos += r.cap
		}
		e := r.buf[pos]
		if e.Time.IsZero() {
			break
		}
		res = append(res, e)
	}
	return res
}

type respRec struct {
	http.ResponseWriter
	status     int
	bytes      int64
	errPreview string
	previewMax int
}

func (r *respRec) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *respRec) Write(p []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	if r.status >= 400 && r.previewMax > 0 && len(r.errPreview) < r.previewMax {
		need := r.previewMax - len(r.errPreview)
		if need > 0 {
			if len(p) > need {
				r.errPreview += string(p[:need])
			} else {
				r.errPreview += string(p)
			}
		}
	}
	n, err := r.ResponseWriter.Write(p)
	r.bytes += int64(n)
	return n, err
}

func withAuditAndAuth(s *Server, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		path := r.URL.Path
		ip := clientIP(r, s.cfg.TrustProxyHeaders)

		rw := &respRec{ResponseWriter: w, status: 0, previewMax: 1024}

		// auth: enabled -> protect everything except /health
		user := "anonymous"
		if s.cfg.AuthEnabled && !isPublicPath(path) {
			token := extractToken(r)
			if token == "" {
				writeAuthErr(rw, http.StatusUnauthorized)
				s.addLog(start, user, r, ip, http.StatusUnauthorized, 0, rw.bytes, "missing api key")
				return
			}
			u, ok := s.cfg.APIKeys[token]
			if !ok {
				writeAuthErr(rw, http.StatusUnauthorized)
				s.addLog(start, user, r, ip, http.StatusUnauthorized, 0, rw.bytes, "invalid api key")
				return
			}
			if strings.TrimSpace(u) != "" {
				user = u
			} else {
				user = "api-key"
			}
			r = r.WithContext(context.WithValue(r.Context(), ctxUser, user))
		} else if s.cfg.AuthEnabled {
			// public endpoint while auth is enabled
			user = "public"
		}

		next.ServeHTTP(rw, r)

		status := rw.status
		if status == 0 {
			status = http.StatusOK
		}
		dur := time.Since(start)
		errMsg := strings.TrimSpace(rw.errPreview)
		if len(errMsg) > 300 {
			errMsg = errMsg[:300] + "..."
		}
		s.addLog(start, user, r, ip, status, dur.Milliseconds(), rw.bytes, errMsg)
	})
}

func (s *Server) addLog(t time.Time, user string, r *http.Request, ip string, status int, durMs int64, bytes int64, errMsg string) {
	e := LogEntry{
		Time:       t,
		User:       user,
		Method:     r.Method,
		Path:       r.URL.Path,
		Status:     status,
		DurationMs: durMs,
		IP:         ip,
		Bytes:      bytes,
		Error:      "",
	}
	if rr, ok := r.Context().Value(ctxUser).(string); ok && rr != "" {
		e.User = rr
	}
	if errMsg != "" {
		e.Error = errMsg
	}

	// When status>=400, also copy into errors ring.
	s.logs.Add(e)
	if status >= 400 {
		s.errs.Add(e)
	}
}

func isPublicPath(path string) bool {
	return path == "/health"
}

func extractToken(r *http.Request) string {
	// 1) X-API-Key
	if v := strings.TrimSpace(r.Header.Get("X-API-Key")); v != "" {
		return v
	}
	// 2) Authorization: Bearer <token>
	a := strings.TrimSpace(r.Header.Get("Authorization"))
	if a == "" {
		return ""
	}
	parts := strings.Fields(a)
	if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
		return strings.TrimSpace(parts[1])
	}
	return ""
}

func writeAuthErr(w http.ResponseWriter, status int) {
	// keep it simple (n8n-friendly)
	http.Error(w, "unauthorized", status)
}

func clientIP(r *http.Request, trustProxy bool) string {
	if trustProxy {
		if v := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); v != "" {
			// first item is the original client
			if i := strings.Index(v, ","); i >= 0 {
				v = v[:i]
			}
			return strings.TrimSpace(v)
		}
		if v := strings.TrimSpace(r.Header.Get("X-Real-IP")); v != "" {
			return v
		}
	}
	// fallback: RemoteAddr might include port
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}
