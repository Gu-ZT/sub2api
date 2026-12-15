package proxyutil

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"

	"github.com/sagernet/sing-shadowsocks"
	"github.com/sagernet/sing-shadowsocks/shadowaead"
	"github.com/sagernet/sing-shadowsocks/shadowaead_2022"
	E "github.com/sagernet/sing/common/exceptions"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
	"github.com/stretchr/testify/require"
)

type testSSRelayHandler struct {
	t *testing.T
}

func (h *testSSRelayHandler) NewConnection(ctx context.Context, conn net.Conn, metadata M.Metadata) error {
	defer func() { _ = conn.Close() }()
	target, err := (&net.Dialer{}).DialContext(ctx, "tcp", metadata.Destination.String())
	if err != nil {
		return err
	}
	defer func() { _ = target.Close() }()

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, _ = io.Copy(target, conn)
	}()
	go func() {
		defer wg.Done()
		_, _ = io.Copy(conn, target)
	}()
	wg.Wait()
	return nil
}

func (h *testSSRelayHandler) NewPacketConnection(_ context.Context, conn N.PacketConn, _ M.Metadata) error {
	_ = conn.Close()
	return nil
}

func (h *testSSRelayHandler) NewError(_ context.Context, err error) {
	if err != nil && !E.IsClosed(err) {
		h.t.Logf("ss server error: %v", err)
	}
}

func startLocalSSServer(t *testing.T, method, password string) string {
	t.Helper()
	handler := &testSSRelayHandler{t: t}
	var svc shadowsocks.Service
	var err error
	if method == "2022-blake3-aes-128-gcm" || method == "2022-blake3-aes-256-gcm" || method == "2022-blake3-chacha20-poly1305" {
		svc, err = shadowaead_2022.NewServiceWithPassword(method, password, 500, handler, nil)
	} else {
		svc, err = shadowaead.NewService(method, nil, password, 500, handler)
	}
	require.NoError(t, err)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = ln.Close() })

	go func() {
		for {
			conn, acceptErr := ln.Accept()
			if acceptErr != nil {
				return
			}
			go func(c net.Conn) {
				_ = svc.NewConnection(context.Background(), c, M.Metadata{
					Source: M.SocksaddrFromNet(c.RemoteAddr()),
				})
			}(conn)
		}
	}()
	return ln.Addr().String()
}

func TestConfigureTransportProxy_Shadowsocks(t *testing.T) {
	backendHTTP := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("hello-over-ss:" + r.URL.Path))
	}))
	defer backendHTTP.Close()

	backendTLS := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("hello-tls-over-ss:" + r.URL.Path))
	}))
	defer backendTLS.Close()

	var psk16 [16]byte
	_, err := rand.Read(psk16[:])
	require.NoError(t, err)
	ss2022Pass := base64.StdEncoding.EncodeToString(psk16[:])

	cases := []struct {
		name     string
		method   string
		password string
		sip002   bool
	}{
		{name: "aes-256-gcm plaintext", method: "aes-256-gcm", password: "test-password-123"},
		{name: "chacha20-ietf-poly1305 SIP002", method: "chacha20-ietf-poly1305", password: "p@ss:word", sip002: true},
		{name: "2022-blake3-aes-128-gcm", method: "2022-blake3-aes-128-gcm", password: ss2022Pass},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ssAddr := startLocalSSServer(t, tc.method, tc.password)
			var rawProxyURL string
			if tc.sip002 {
				rawProxyURL = "ss://" + base64.RawURLEncoding.EncodeToString([]byte(tc.method+":"+tc.password)) + "@" + ssAddr
			} else {
				u := &url.URL{
					Scheme: "ss",
					User:   url.UserPassword(tc.method, tc.password),
					Host:   ssAddr,
				}
				rawProxyURL = u.String()
			}
			parsed, err := url.Parse(rawProxyURL)
			require.NoError(t, err)

			// 1. HTTP over SS
			httpTransport := &http.Transport{}
			require.NoError(t, ConfigureTransportProxy(httpTransport, parsed))
			require.Nil(t, httpTransport.Proxy)
			require.NotNil(t, httpTransport.DialContext)

			httpClient := &http.Client{Transport: httpTransport}
			resp, err := httpClient.Get(backendHTTP.URL + "/ping")
			require.NoError(t, err)
			body, err := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			require.NoError(t, err)
			require.Equal(t, "hello-over-ss:/ping", string(body))

			// 2. HTTPS over SS
			tlsTransport := backendTLS.Client().Transport.(*http.Transport).Clone()
			require.NoError(t, ConfigureTransportProxy(tlsTransport, parsed))
			tlsClient := &http.Client{Transport: tlsTransport}
			tlsResp, err := tlsClient.Get(backendTLS.URL + "/secure")
			require.NoError(t, err)
			tlsBody, err := io.ReadAll(tlsResp.Body)
			_ = tlsResp.Body.Close()
			require.NoError(t, err)
			require.Equal(t, "hello-tls-over-ss:/secure", string(tlsBody))
		})
	}
}

func TestNewShadowsocksDialContext_Errors(t *testing.T) {
	u, _ := url.Parse("ss://invalid-cipher:pass@127.0.0.1:8388")
	_, err := NewShadowsocksDialContext(u)
	require.Error(t, err)

	valid, _ := url.Parse("ss://aes-256-gcm:pass@127.0.0.1:8388")
	dialCtx, err := NewShadowsocksDialContext(valid)
	require.NoError(t, err)

	_, err = dialCtx(context.Background(), "udp", "example.com:53")
	require.ErrorContains(t, err, "unsupported network")
}
