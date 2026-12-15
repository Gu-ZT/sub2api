package proxyurl

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

// ShadowsocksMethodKind 标识 Shadowsocks 加密方式所属的协议族。
type ShadowsocksMethodKind int

const (
	ShadowsocksMethodUnsupported ShadowsocksMethodKind = iota
	ShadowsocksMethodNone
	ShadowsocksMethodAEAD
	ShadowsocksMethodAEAD2022
	ShadowsocksMethodStream
)

var shadowsocksMethodKinds = map[string]ShadowsocksMethodKind{
	// AEAD
	"aes-128-gcm":            ShadowsocksMethodAEAD,
	"aes-192-gcm":            ShadowsocksMethodAEAD,
	"aes-256-gcm":            ShadowsocksMethodAEAD,
	"chacha20-ietf-poly1305": ShadowsocksMethodAEAD,
	"xchacha20-ietf-poly1305": ShadowsocksMethodAEAD,
	// AEAD 2022
	"2022-blake3-aes-128-gcm":       ShadowsocksMethodAEAD2022,
	"2022-blake3-aes-256-gcm":       ShadowsocksMethodAEAD2022,
	"2022-blake3-chacha20-poly1305": ShadowsocksMethodAEAD2022,
	// Legacy stream ciphers
	"aes-128-ctr":   ShadowsocksMethodStream,
	"aes-192-ctr":   ShadowsocksMethodStream,
	"aes-256-ctr":   ShadowsocksMethodStream,
	"aes-128-cfb":   ShadowsocksMethodStream,
	"aes-192-cfb":   ShadowsocksMethodStream,
	"aes-256-cfb":   ShadowsocksMethodStream,
	"chacha20-ietf": ShadowsocksMethodStream,
	"xchacha20":     ShadowsocksMethodStream,
	"rc4-md5":       ShadowsocksMethodStream,
	// Plain
	"none": ShadowsocksMethodNone,
}

// LookupShadowsocksMethod 返回规范化后的加密方式名称及所属协议族。
func LookupShadowsocksMethod(method string) (string, ShadowsocksMethodKind) {
	normalized := strings.ToLower(strings.TrimSpace(method))
	kind, ok := shadowsocksMethodKinds[normalized]
	if !ok {
		return normalized, ShadowsocksMethodUnsupported
	}
	return normalized, kind
}

// ValidateShadowsocksCredentials 校验 Shadowsocks 加密方式与密码（或 SS-2022 PSK）。
// 返回规范化（小写去空白）的加密方式名称。错误信息绝不包含密码原文。
func ValidateShadowsocksCredentials(method, password string) (string, error) {
	normalized, kind := LookupShadowsocksMethod(method)
	if normalized == "" {
		return "", errors.New("shadowsocks encryption method is required")
	}
	if kind == ShadowsocksMethodUnsupported {
		return "", fmt.Errorf("unsupported shadowsocks method %q", normalized)
	}
	if kind == ShadowsocksMethodNone {
		return normalized, nil
	}
	if password == "" {
		return "", fmt.Errorf("shadowsocks password is required for method %q", normalized)
	}
	if kind == ShadowsocksMethodAEAD2022 {
		if _, err := ParseShadowsocks2022PSKs(normalized, password); err != nil {
			return "", err
		}
	}
	return normalized, nil
}

// ParseShadowsocks2022PSKs 解析并校验 Shadowsocks 2022 的 Base64 PSK 列表（支持 iPSK:uPSK）。
func ParseShadowsocks2022PSKs(method, password string) ([][]byte, error) {
	expectedLen := 32
	if method == "2022-blake3-aes-128-gcm" {
		expectedLen = 16
	}
	segments := strings.Split(password, ":")
	if method == "2022-blake3-chacha20-poly1305" && len(segments) > 1 {
		return nil, fmt.Errorf("shadowsocks method %q does not support multi-user PSK", method)
	}
	psks := make([][]byte, 0, len(segments))
	for _, seg := range segments {
		if seg == "" {
			return nil, fmt.Errorf("invalid shadowsocks 2022 PSK for method %q", method)
		}
		decoded, err := decodeBase64Bytes(seg)
		if err != nil {
			return nil, fmt.Errorf("invalid shadowsocks 2022 base64 PSK for method %q", method)
		}
		if len(decoded) != expectedLen {
			return nil, fmt.Errorf("invalid shadowsocks 2022 PSK length for method %q: got %d bytes, want %d", method, len(decoded), expectedLen)
		}
		psks = append(psks, decoded)
	}
	return psks, nil
}

func decodeBase64Bytes(s string) ([]byte, error) {
	for _, enc := range []*base64.Encoding{
		base64.StdEncoding,
		base64.RawStdEncoding,
		base64.URLEncoding,
		base64.RawURLEncoding,
	} {
		if b, err := enc.DecodeString(s); err == nil {
			return b, nil
		}
	}
	return nil, errors.New("invalid base64")
}

func decodeShadowsocksBase64(s string) (string, error) {
	for _, enc := range []*base64.Encoding{
		base64.RawURLEncoding,
		base64.URLEncoding,
		base64.RawStdEncoding,
		base64.StdEncoding,
	} {
		if b, err := enc.DecodeString(s); err == nil {
			return string(b), nil
		}
	}
	return "", errors.New("invalid base64")
}
