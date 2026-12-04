package web

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// LocalOnly allows the loopback name/addresses and direct private-LAN IP
// addresses used by the Windows-hosted app. Public hostnames are rejected so
// DNS rebinding cannot turn a third-party web origin into a trusted API origin.
func LocalOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !localHost(r.Host) {
			http.Error(w, "host is not allowed; use localhost or the PC's private LAN IP", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func localHost(hostPort string) bool {
	host := hostPort
	if parsed, _, err := net.SplitHostPort(hostPort); err == nil {
		host = parsed
	}
	host = strings.TrimSuffix(strings.Trim(strings.ToLower(host), "[]"), ".")
	if host == "localhost" {
		return true
	}
	addr, err := netip.ParseAddr(host)
	return err == nil && (addr.IsLoopback() || addr.IsPrivate())
}
