// Package listen chooses the network used to bind TCP listeners.
package listen

import (
	"net"
	"net/netip"
)

// Network returns the network ("tcp4", "tcp6" or "tcp") to pass to net.Listen for the host:port
// address addr:
//
//   - An IPv4 literal, including 0.0.0.0 and IPv4-mapped IPv6 such as ::ffff:127.0.0.1, returns
//     "tcp4".
//   - An IPv6 literal, including [::], returns "tcp6".
//   - An empty host (":2500") returns "tcp4", which preserves the behavior of earlier versions.
//   - Any other host name returns "tcp".
//
// Go treats an unspecified address with network "tcp" as a wildcard that may accept both IPv4 and
// IPv6, so "tcp" is only used when the host is a name.
func Network(addr string) string {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return "tcp"
	}
	if host == "" {
		return "tcp4"
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return "tcp"
	}
	if ip.Unmap().Is4() {
		return "tcp4"
	}
	return "tcp6"
}
