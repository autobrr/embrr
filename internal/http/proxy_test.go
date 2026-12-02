package http

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testTrustedProxies = []netip.Prefix{
	netip.MustParsePrefix("127.0.0.0/8"),
	netip.MustParsePrefix("10.0.0.0/8"),
	netip.MustParsePrefix("192.168.0.0/16"),
	netip.MustParsePrefix("fc00::/7"),
}

// resolve runs req through resolveClient and returns the request the next handler sees.
func resolve(t *testing.T, trusted []netip.Prefix, req *http.Request) *http.Request {
	t.Helper()

	var got *http.Request
	resolveClient(trusted)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got = r
	})).ServeHTTP(httptest.NewRecorder(), req)

	require.NotNil(t, got)

	return got
}

func TestResolveClient(t *testing.T) {
	tests := []struct {
		name         string
		remoteAddr   string
		forwarded    []string
		proto        string
		wantAddr     string
		wantHTTPS    bool
		wantViaProxy bool
	}{
		{name: "untrusted peer", remoteAddr: "203.0.113.9:4711", forwarded: []string{"198.51.100.1"}, proto: "https", wantAddr: "203.0.113.9"},
		{name: "untrusted peer with a trusted chain", remoteAddr: "203.0.113.9:4711", forwarded: []string{"10.0.0.3"}, wantAddr: "203.0.113.9"},
		{name: "trusted peer", remoteAddr: "10.0.0.2:4711", forwarded: []string{"203.0.113.7"}, proto: "https", wantAddr: "203.0.113.7", wantHTTPS: true, wantViaProxy: true},
		{name: "trusted peer without headers", remoteAddr: "10.0.0.2:4711", wantAddr: "10.0.0.2", wantViaProxy: true},
		{name: "spoofed entries left of the client", remoteAddr: "10.0.0.2:4711", forwarded: []string{"198.51.100.1, 203.0.113.7"}, wantAddr: "203.0.113.7", wantViaProxy: true},
		{name: "spoofed trusted entry left of the client", remoteAddr: "10.0.0.2:4711", forwarded: []string{"10.0.0.9, 203.0.113.7"}, wantAddr: "203.0.113.7", wantViaProxy: true},
		{name: "trusted hops are skipped", remoteAddr: "10.0.0.2:4711", forwarded: []string{"198.51.100.1, 203.0.113.7, 10.0.0.3"}, wantAddr: "203.0.113.7", wantViaProxy: true},
		{name: "headers are joined", remoteAddr: "10.0.0.2:4711", forwarded: []string{"198.51.100.1", "203.0.113.7, 10.0.0.3"}, wantAddr: "203.0.113.7", wantViaProxy: true},
		{name: "client on the lan", remoteAddr: "10.0.0.2:4711", forwarded: []string{"192.168.1.50"}, wantAddr: "192.168.1.50", wantViaProxy: true},
		{name: "garbage ends the walk", remoteAddr: "10.0.0.2:4711", forwarded: []string{"203.0.113.7, unknown, 10.0.0.3"}, wantAddr: "10.0.0.3", wantViaProxy: true},
		{name: "garbage from the nearest proxy", remoteAddr: "10.0.0.2:4711", forwarded: []string{"unknown"}, wantAddr: "10.0.0.2", wantViaProxy: true},
		{name: "entry with a port", remoteAddr: "10.0.0.2:4711", forwarded: []string{"203.0.113.7:4711"}, wantAddr: "203.0.113.7", wantViaProxy: true},
		{name: "ipv6 entry with a port", remoteAddr: "10.0.0.2:4711", forwarded: []string{"[2001:db8::1]:443"}, wantAddr: "2001:db8::1", wantViaProxy: true},
		{name: "mapped trusted hop", remoteAddr: "10.0.0.2:4711", forwarded: []string{"203.0.113.7, ::ffff:10.0.0.3"}, wantAddr: "203.0.113.7", wantViaProxy: true},
		{name: "mapped peer", remoteAddr: "[::ffff:127.0.0.1]:4711", forwarded: []string{"203.0.113.7"}, wantAddr: "203.0.113.7", wantViaProxy: true},
		{name: "ipv6 peer", remoteAddr: "[fd00::2]:4711", forwarded: []string{"2001:db8::7"}, wantAddr: "2001:db8::7", wantViaProxy: true},
		{name: "proto chain starting with https", remoteAddr: "10.0.0.2:4711", proto: "https, http", wantAddr: "10.0.0.2", wantHTTPS: true, wantViaProxy: true},
		{name: "proto chain starting with http", remoteAddr: "10.0.0.2:4711", proto: "http, https", wantAddr: "10.0.0.2", wantViaProxy: true},
		{name: "proto upper case", remoteAddr: "10.0.0.2:4711", proto: "HTTPS", wantAddr: "10.0.0.2", wantHTTPS: true, wantViaProxy: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.RemoteAddr = tt.remoteAddr
			for _, value := range tt.forwarded {
				req.Header.Add("X-Forwarded-For", value)
			}
			if tt.proto != "" {
				req.Header.Set("X-Forwarded-Proto", tt.proto)
			}

			got := resolve(t, testTrustedProxies, req)

			assert.Equal(t, tt.wantAddr, clientAddr(got).String())
			assert.Equal(t, tt.wantHTTPS, isHTTPS(got))
			assert.Equal(t, tt.wantViaProxy, fromTrustedProxy(got))
			assert.Equal(t, tt.remoteAddr, got.RemoteAddr, "the peer stays in RemoteAddr")
		})
	}

	t.Run("no trusted proxies", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "127.0.0.1:4711"
		req.Header.Set("X-Forwarded-For", "203.0.113.7")
		req.Header.Set("X-Forwarded-Proto", "https")

		got := resolve(t, nil, req)

		assert.Equal(t, "127.0.0.1", clientAddr(got).String())
		assert.False(t, isHTTPS(got))
		assert.False(t, fromTrustedProxy(got))
	})

	t.Run("unparsable peer", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "@"
		req.Header.Set("X-Forwarded-For", "203.0.113.7")

		got := resolve(t, testTrustedProxies, req)

		assert.False(t, clientAddr(got).IsValid())
		assert.False(t, fromTrustedProxy(got))
	})
}

func TestClientAddr_WithoutMiddleware(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "10.0.0.2:4711"
	req.Header.Set("X-Forwarded-For", "203.0.113.7")

	assert.Equal(t, "10.0.0.2", clientAddr(req).String(), "nothing but the peer is believed")
	assert.False(t, fromTrustedProxy(req))
}

func TestIsHTTPS(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	assert.False(t, isHTTPS(req))

	req.Header.Set("X-Forwarded-Proto", "https")
	assert.False(t, isHTTPS(req), "the header alone is not believed")

	req.TLS = &tls.ConnectionState{}
	assert.True(t, isHTTPS(req))
}

func TestLimiterKey(t *testing.T) {
	tests := []struct {
		remoteAddr string
		want       string
	}{
		{remoteAddr: "203.0.113.7:4711", want: "203.0.113.7"},
		{remoteAddr: "[::ffff:203.0.113.7]:4711", want: "203.0.113.7"},
		{remoteAddr: "[2001:db8:1:2:3:4:5:6]:4711", want: "2001:db8:1:2::/64"},
		{remoteAddr: "[2001:db8:1:2:ffff::1]:4711", want: "2001:db8:1:2::/64"},
		{remoteAddr: "[2001:db8:1:3::1]:4711", want: "2001:db8:1:3::/64"},
	}
	for _, tt := range tests {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = tt.remoteAddr

		assert.Equalf(t, tt.want, limiterKey(resolve(t, nil, req)), "limiterKey(%s)", tt.remoteAddr)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "10.0.0.2:4711"
	req.Header.Set("X-Forwarded-For", "2001:db8:1:2::99")

	assert.Equal(t, "2001:db8:1:2::/64", limiterKey(resolve(t, testTrustedProxies, req)), "the client behind a trusted proxy")
}
