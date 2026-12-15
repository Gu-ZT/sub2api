package proxyutil

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/proxyurl"
	"github.com/sagernet/sing-shadowsocks"
	"github.com/sagernet/sing-shadowsocks/shadowaead"
	"github.com/sagernet/sing-shadowsocks/shadowaead_2022"
	"github.com/sagernet/sing-shadowsocks/shadowstream"
	M "github.com/sagernet/sing/common/metadata"
)

const (
	// ssDialTimeout 限制到 Shadowsocks 代理自身的 TCP 建连耗时。
	ssDialTimeout = 10 * time.Second
	// ssDialKeepAlive 与 Go 默认 keepalive 探测间隔保持一致。
	ssDialKeepAlive = 30 * time.Second
)

// ssForwardDialer 是 Shadowsocks dialer 的底层拨号器，避免零值 net.Dialer 无超时阻塞。
var ssForwardDialer = &net.Dialer{
	Timeout:   ssDialTimeout,
	KeepAlive: ssDialKeepAlive,
}

// NewShadowsocksDialContext 根据 ss:// 代理 URL 构建支持 ctx 超时/取消的 DialContext 函数。
// 目标域名通过 M.ParseSocksaddr 保留为 FQDN 发送给 Shadowsocks 服务端做远程 DNS 解析。
func NewShadowsocksDialContext(proxyURL *url.URL) (func(ctx context.Context, network, addr string) (net.Conn, error), error) {
	if proxyURL == nil {
		return nil, fmt.Errorf("shadowsocks proxy URL is nil")
	}

	_, normalized, err := proxyurl.Parse(proxyURL.String())
	if err != nil {
		return nil, err
	}
	if normalized == nil || !strings.EqualFold(normalized.Scheme, "ss") {
		return nil, fmt.Errorf("invalid shadowsocks proxy URL scheme")
	}

	methodName := normalized.User.Username()
	password, _ := normalized.User.Password()

	ssMethod, err := newShadowsocksMethod(methodName, password)
	if err != nil {
		return nil, err
	}
	serverHost := normalized.Host

	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		switch network {
		case "tcp", "tcp4", "tcp6":
		default:
			return nil, fmt.Errorf("shadowsocks unsupported network: %s", network)
		}

		destination := M.ParseSocksaddr(addr)
		if !destination.IsValid() || destination.Port == 0 {
			return nil, fmt.Errorf("shadowsocks invalid destination address: %s", addr)
		}

		rawConn, dialErr := ssForwardDialer.DialContext(ctx, "tcp", serverHost)
		if dialErr != nil {
			return nil, dialErr
		}

		ssConn, wrapErr := ssMethod.DialConn(rawConn, destination)
		if wrapErr != nil {
			_ = rawConn.Close()
			return nil, fmt.Errorf("shadowsocks handshake failed: %w", wrapErr)
		}
		return ssConn, nil
	}, nil
}

func newShadowsocksMethod(method, password string) (shadowsocks.Method, error) {
	normalized, kind := proxyurl.LookupShadowsocksMethod(method)
	switch kind {
	case proxyurl.ShadowsocksMethodNone:
		return shadowsocks.NewNone(), nil
	case proxyurl.ShadowsocksMethodAEAD:
		m, err := shadowaead.New(normalized, nil, password)
		if err != nil {
			return nil, fmt.Errorf("create shadowsocks aead method: %w", err)
		}
		return m, nil
	case proxyurl.ShadowsocksMethodAEAD2022:
		psks, err := proxyurl.ParseShadowsocks2022PSKs(normalized, password)
		if err != nil {
			return nil, err
		}
		m, err := shadowaead_2022.New(normalized, psks, nil)
		if err != nil {
			return nil, fmt.Errorf("create shadowsocks 2022 method: %w", err)
		}
		return m, nil
	case proxyurl.ShadowsocksMethodStream:
		m, err := shadowstream.New(normalized, nil, password)
		if err != nil {
			return nil, fmt.Errorf("create shadowsocks stream method: %w", err)
		}
		return m, nil
	default:
		return nil, fmt.Errorf("unsupported shadowsocks method %q", normalized)
	}
}
