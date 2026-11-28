// Package auth trusts identity headers set by Authelia via the reverse proxy.
package auth

import (
	"context"
	"net"
	"net/http"
	"net/netip"

	"github.com/cinefilodelcazzo/api/internal/httpx"
)

type User struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Name     string `json:"name"`
}

type ctxKey struct{}

func FromContext(ctx context.Context) User {
	u, _ := ctx.Value(ctxKey{}).(User)
	return u
}

func WithUser(ctx context.Context, u User) context.Context {
	return context.WithValue(ctx, ctxKey{}, u)
}

// Middleware rejects requests without a Remote-User header coming from a trusted proxy.
// If devUser is non-empty every request is authenticated as that user.
func Middleware(trusted []netip.Prefix, devUser string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var u User
			if devUser != "" {
				u = User{Username: devUser, Name: devUser}
			} else {
				if !fromTrusted(r.RemoteAddr, trusted) {
					httpx.Error(w, http.StatusUnauthorized, "untrusted source")
					return
				}
				u = User{
					Username: r.Header.Get("Remote-User"),
					Email:    r.Header.Get("Remote-Email"),
					Name:     r.Header.Get("Remote-Name"),
				}
			}
			if u.Username == "" {
				httpx.Error(w, http.StatusUnauthorized, "not authenticated")
				return
			}
			next.ServeHTTP(w, r.WithContext(WithUser(r.Context(), u)))
		})
	}
}

func fromTrusted(remoteAddr string, trusted []netip.Prefix) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return false
	}
	ip = ip.Unmap()
	for _, p := range trusted {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}
