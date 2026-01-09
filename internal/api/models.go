package api

type Config struct {
	DotplusBin     string
	MaxUploadMB    int
	MaxConcurrency int

	// Auth
	// APIKeys maps token -> user.
	APIKeys map[string]string
	// If false, auth middleware is disabled (all endpoints open).
	AuthEnabled bool

	// In-memory ring buffers (no DB)
	LogCapacity   int
	ErrorCapacity int

	// If true, use X-Forwarded-For / X-Real-IP for client IP extraction.
	TrustProxyHeaders bool
}
