package http

import (
	"context"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strings"
)

type clientKey struct{}

// client is what resolveClient works out about who sent a request.
type client struct {
	// addr is the address of the client, behind any trusted proxies. It is the zero Addr when the
	// peer address does not parse, which a TCP listener never gives.
	addr netip.Addr

	// https is set when a trusted proxy says the client used HTTPS.
	https bool

	// viaProxy is set when the peer is a trusted proxy, whose headers the server believes.
	viaProxy bool
}

// resolveClient believes X-Forwarded-For and X-Forwarded-Proto from the peers in trusted and ignores
// them from everyone else. It leaves r.RemoteAddr as the peer; clientAddr, limiterKey and isHTTPS
// give what it found.
func resolveClient(trusted []netip.Prefix) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			peer, _ := parseRemoteAddr(r.RemoteAddr)
			c := client{addr: peer}

			if peer.IsValid() && inPrefixes(trusted, peer) {
				c.viaProxy = true

				if addr, ok := forwardedFor(r.Header.Values("X-Forwarded-For"), trusted); ok {
					c.addr = addr
				}

				// A chain of proxies can send a list, and the first entry is the scheme the client used.
				proto, _, _ := strings.Cut(r.Header.Get("X-Forwarded-Proto"), ",")
				c.https = strings.EqualFold(strings.TrimSpace(proto), "https")
			}

			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), clientKey{}, c)))
		})
	}
}

func requestClient(r *http.Request) client {
	if c, ok := r.Context().Value(clientKey{}).(client); ok {
		return c
	}

	// Outside resolveClient nothing is believed but the peer.
	addr, _ := parseRemoteAddr(r.RemoteAddr)

	return client{addr: addr}
}

// clientAddr returns the address of the client that sent r, behind any trusted proxies.
func clientAddr(r *http.Request) netip.Addr {
	return requestClient(r).addr
}

// limiterKey returns the key a per-client limit counts r under: the client address, with IPv6
// grouped by /64, the smallest block an ISP assigns, so one client cannot get a fresh key for every
// address in its prefix.
func limiterKey(r *http.Request) string {
	addr := clientAddr(r)
	if addr.Is6() {
		return netip.PrefixFrom(addr, 64).Masked().String()
	}

	return addr.String()
}

// isHTTPS reports whether the client reached the server over HTTPS, directly or through a trusted
// proxy.
func isHTTPS(r *http.Request) bool {
	return r.TLS != nil || requestClient(r).https
}

// fromTrustedProxy reports whether the peer that sent r is a trusted proxy.
func fromTrustedProxy(r *http.Request) bool {
	return requestClient(r).viaProxy
}

// forwardedFor walks X-Forwarded-For from the right, where the nearest proxy appended the address it
// saw, past the trusted proxies to the first address outside them. Everything left of that address
// came from the client and is ignored. A chain of trusted addresses only, like a client on the LAN
// behind a proxy on the LAN, gives the left-most one. An entry that is not an address ends the walk,
// since nothing left of it can be trusted.
func forwardedFor(values []string, trusted []netip.Prefix) (netip.Addr, bool) {
	var addr netip.Addr

	for _, value := range slices.Backward(values) {
		entries := strings.Split(value, ",")

		for _, entry := range slices.Backward(entries) {
			entry = strings.TrimSpace(entry)
			if entry == "" {
				continue
			}

			next, ok := parseForwardedAddr(entry)
			if !ok {
				return addr, addr.IsValid()
			}

			addr = next
			if !inPrefixes(trusted, addr) {
				return addr, true
			}
		}
	}

	return addr, addr.IsValid()
}

// parseForwardedAddr reads an X-Forwarded-For entry, which some proxies send with a port. Mapped
// IPv4 is unmapped and zones are dropped, so neither can slip an address past the trusted ranges.
func parseForwardedAddr(entry string) (netip.Addr, bool) {
	addr, err := netip.ParseAddr(entry)
	if err != nil {
		addrPort, err := netip.ParseAddrPort(entry)
		if err != nil {
			return netip.Addr{}, false
		}

		addr = addrPort.Addr()
	}

	return addr.Unmap().WithZone(""), true
}

func parseRemoteAddr(remoteAddr string) (netip.Addr, bool) {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}

	addr, err := netip.ParseAddr(host)
	if err != nil {
		return netip.Addr{}, false
	}

	return addr.Unmap().WithZone(""), true
}

func inPrefixes(prefixes []netip.Prefix, addr netip.Addr) bool {
	return slices.ContainsFunc(prefixes, func(p netip.Prefix) bool { return p.Contains(addr) })
}
