package middleware

import (
	"net/http"
	"time"
)

func Timeout(d time.Duration, next http.Handler) http.Handler {
	return http.TimeoutHandler(next, d, "request timeout")
}

const DefaultIdleTimeout = 60 * time.Second

const DefaultReadHeaderTimeout = 5 * time.Second
// rev 4 (2026-12-15): refine formatting (check=43ms, ref=e4b4)
// rev 5 (2026-12-26): adjust setup (check=115ms, ref=dfec)
