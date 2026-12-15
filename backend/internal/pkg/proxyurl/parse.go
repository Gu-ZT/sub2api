// Package proxyurl 提供代理 URL 的统一验证（fail-fast，无效代理不回退直连）
//
// 所有需要解析代理 URL 的地方必须通过此包的 Parse 函数。
// 直接使用 url.Parse 处理代理 URL 是被禁止的。
// 这确保了 fail-fast 行为：无效代理配置在创建时立即失败，
// 而不是在运行时静默回退到直连（产生 IP 关联风险）。
package proxyurl

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// allowedSchemes 代理协议白名单
var allowedSchemes = map[string]bool{
	"http":    true,
	"https":   true,
	"socks5":  true,
	"socks5h": true,
	"ss":      true,
}

// Parse 解析并验证代理 URL。
//
// 语义:
//   - 空字符串 → ("", nil, nil)，表示直连
//   - 非空且有效 → (trimmed, *url.URL, nil)
//   - 非空但无效 → ("", nil, error)，fail-fast 不回退
//
// 验证规则:
//   - TrimSpace 后为空视为直连
//   - url.Parse 失败返回 error（不含原始 URL，防凭据泄露）
//   - Host 为空返回 error（用 Redacted() 脱敏）
//   - Scheme 必须为 http/https/socks5/socks5h/ss
//   - socks5:// 自动升级为 socks5h://（确保 DNS 由代理端解析，防止 DNS 泄漏）
//   - ss:// 支持明文 method:password@host:port、SIP002 Base64 userinfo 及旧版整段 Base64，规范化为 ss://method:password@host:port
func Parse(raw string) (trimmed string, parsed *url.URL, err error) {
	trimmed = strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil, nil
	}

	parsed, err = url.Parse(trimmed)
	if err != nil {
		// 不使用 %w 包装，避免 url.Parse 的底层错误消息泄漏原始 URL（可能含凭据）
		return "", nil, fmt.Errorf("invalid proxy URL: %v", err)
	}

	if parsed.Host == "" || parsed.Hostname() == "" {
		return "", nil, fmt.Errorf("proxy URL missing host: %s", parsed.Redacted())
	}

	scheme := strings.ToLower(parsed.Scheme)
	if !allowedSchemes[scheme] {
		return "", nil, fmt.Errorf("unsupported proxy scheme %q (allowed: http, https, socks5, socks5h, ss)", scheme)
	}

	// 自动升级 socks5 → socks5h，确保 DNS 由代理端解析，防止 DNS 泄漏。
	// Go 的 golang.org/x/net/proxy 对 socks5:// 默认在客户端本地解析 DNS，
	// 仅 socks5h:// 才将域名发送给代理端做远程 DNS 解析。
	if scheme == "socks5" {
		parsed.Scheme = "socks5h"
		trimmed = parsed.String()
	} else if scheme == "ss" {
		parsed, err = normalizeShadowsocksURL(parsed)
		if err != nil {
			return "", nil, err
		}
		trimmed = parsed.String()
	}

	return trimmed, parsed, nil
}

func normalizeShadowsocksURL(parsed *url.URL) (*url.URL, error) {
	if hasShadowsocksPlugin(parsed) {
		return nil, fmt.Errorf("shadowsocks SIP003 plugin is not supported")
	}

	// 旧版整段 Base64 格式：ss://<base64(method:password@host:port)>[#remark]
	// 此时 url.Parse 会把整个 base64 字符串当作 Host，且没有 User 和 Port。
	if parsed.User == nil && parsed.Port() == "" {
		decoded, err := decodeShadowsocksBase64(parsed.Host)
		if err != nil || !strings.Contains(decoded, "@") {
			return nil, fmt.Errorf("invalid shadowsocks URL: %s", parsed.Redacted())
		}
		reparsed, err := url.Parse("ss://" + decoded)
		if err != nil || reparsed.Host == "" || reparsed.Hostname() == "" {
			return nil, fmt.Errorf("invalid shadowsocks URL")
		}
		if hasShadowsocksPlugin(reparsed) {
			return nil, fmt.Errorf("shadowsocks SIP003 plugin is not supported")
		}
		parsed = reparsed
	}

	portStr := parsed.Port()
	if portStr == "" {
		return nil, fmt.Errorf("shadowsocks proxy URL missing port: %s", parsed.Redacted())
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		return nil, fmt.Errorf("invalid shadowsocks proxy port: %s", parsed.Redacted())
	}

	if parsed.User == nil {
		return nil, fmt.Errorf("shadowsocks proxy URL missing encryption method: %s", parsed.Redacted())
	}

	var method, password string
	username := parsed.User.Username()
	if pass, hasPass := parsed.User.Password(); hasPass {
		method = username
		password = pass
	} else if strings.EqualFold(strings.TrimSpace(username), "none") {
		method = username
		password = ""
	} else {
		// SIP002 Base64 userinfo 格式：ss://<base64(method:password)>@host:port
		decoded, err := decodeShadowsocksBase64(username)
		if err != nil {
			return nil, fmt.Errorf("invalid shadowsocks userinfo encoding: %s", parsed.Redacted())
		}
		idx := strings.IndexByte(decoded, ':')
		if idx <= 0 {
			return nil, fmt.Errorf("invalid shadowsocks userinfo format: %s", parsed.Redacted())
		}
		method = decoded[:idx]
		password = decoded[idx+1:]
	}

	normalizedMethod, err := ValidateShadowsocksCredentials(method, password)
	if err != nil {
		return nil, err
	}

	normalized := &url.URL{
		Scheme: "ss",
		Host:   parsed.Host,
	}
	if normalizedMethod == "none" && password == "" {
		normalized.User = url.User(normalizedMethod)
	} else {
		normalized.User = url.UserPassword(normalizedMethod, password)
	}
	return normalized, nil
}

func hasShadowsocksPlugin(u *url.URL) bool {
	if u == nil {
		return false
	}
	return u.Query().Get("plugin") != "" || strings.Contains(strings.ToLower(u.RawQuery), "plugin=")
}
