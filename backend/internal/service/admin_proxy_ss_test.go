//go:build unit

package service

import (
	"context"
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAdminProxyShadowsocksValidation(t *testing.T) {
	t.Run("create rejects invalid cipher", func(t *testing.T) {
		svc := &adminServiceImpl{proxyRepo: &proxyRepoStub{}}
		_, err := svc.CreateProxy(context.Background(), &CreateProxyInput{
			Name:     "bad-ss",
			Protocol: "ss",
			Host:     "1.2.3.4",
			Port:     8388,
			Username: "unknown-cipher",
			Password: "secret",
		})
		require.Error(t, err)
		require.Contains(t, err.Error(), "unsupported shadowsocks method")
	})

	t.Run("create rejects missing password for non-none cipher", func(t *testing.T) {
		svc := &adminServiceImpl{proxyRepo: &proxyRepoStub{}}
		_, err := svc.CreateProxy(context.Background(), &CreateProxyInput{
			Name:     "no-pass",
			Protocol: "ss",
			Host:     "1.2.3.4",
			Port:     8388,
			Username: "aes-256-gcm",
			Password: "",
		})
		require.Error(t, err)
		require.Contains(t, err.Error(), "shadowsocks password is required")
	})

	t.Run("create rejects invalid SS-2022 PSK length", func(t *testing.T) {
		svc := &adminServiceImpl{proxyRepo: &proxyRepoStub{}}
		_, err := svc.CreateProxy(context.Background(), &CreateProxyInput{
			Name:     "bad-2022",
			Protocol: "ss",
			Host:     "1.2.3.4",
			Port:     8388,
			Username: "2022-blake3-aes-256-gcm",
			Password: base64.StdEncoding.EncodeToString(make([]byte, 16)),
		})
		require.Error(t, err)
		require.Contains(t, err.Error(), "invalid shadowsocks 2022 PSK length")
	})

	t.Run("create normalizes method and succeeds", func(t *testing.T) {
		repo := &creatingProxyRepoStub{proxyRepoStub: &proxyRepoStub{}}
		svc := &adminServiceImpl{proxyRepo: repo}
		got, err := svc.CreateProxy(context.Background(), &CreateProxyInput{
			Name:     "ok-ss",
			Protocol: "SS",
			Host:     "1.2.3.4",
			Port:     8388,
			Username: " AES-256-GCM ",
			Password: "secret",
		})
		require.NoError(t, err)
		require.Equal(t, "ss", got.Protocol)
		require.Equal(t, "aes-256-gcm", got.Username)
		require.Same(t, got, repo.created)
	})

	t.Run("update validates resulting SS proxy", func(t *testing.T) {
		repo := &updatingProxyRepoStub{
			proxyRepoStub: &proxyRepoStub{},
			proxy: &Proxy{
				ID:           7,
				Name:         "ss-node",
				Protocol:     "ss",
				Host:         "1.2.3.4",
				Port:         8388,
				Username:     "aes-256-gcm",
				Password:     "secret",
				FallbackMode: FallbackModeNone,
			},
		}
		svc := &adminServiceImpl{proxyRepo: repo}
		empty := ""
		_, err := svc.UpdateProxy(context.Background(), 7, &UpdateProxyInput{Password: &empty})
		require.Error(t, err)
		require.Equal(t, 0, repo.updateCalls)

		method := "CHACHA20-IETF-POLY1305"
		updated, err := svc.UpdateProxy(context.Background(), 7, &UpdateProxyInput{Username: &method})
		require.NoError(t, err)
		require.Equal(t, "chacha20-ietf-poly1305", updated.Username)
		require.Equal(t, 1, repo.updateCalls)
	})
}

type creatingProxyRepoStub struct {
	*proxyRepoStub
	created *Proxy
}

func (s *creatingProxyRepoStub) Create(_ context.Context, proxy *Proxy) error {
	s.created = proxy
	return nil
}
