package handlers

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"ratelimiter/server/interfaces"
	"strconv"
)

func NewProxy(target *url.URL) *httputil.ReverseProxy {
	proxy := httputil.NewSingleHostReverseProxy(target)
	return proxy
}
func ProxyRequestHandler(proxy *httputil.ReverseProxy, url *url.URL, endpoint string, rl interfaces.RateLimiter) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		r.URL.Host = url.Host
		r.URL.Scheme = url.Scheme
		r.Header.Set("X-Forwarded-Host", r.Header.Get("Host"))
		r.Host = url.Host
		switch r.Method {
		case http.MethodGet, http.MethodDelete, http.MethodPut, http.MethodPost:
			username := r.PathValue("username")
			if !rl.DoesUserExist(username) {
				http.Error(w, "User not found", http.StatusNotFound)
				return
			}
			rl.RefreshTokensIfNeeded(username)

			allowed, _, err := rl.TryConsumeToken(username)
			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			if !allowed {
				retryAfter := rl.GetSecondsUntilRefresh(username)
				w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
				http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
				return
			}

		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		proxy.ServeHTTP(w, r)
	}
}
