package proxyurl

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestParse_空字符串直连(t *testing.T) {
	trimmed, parsed, err := Parse("")
	if err != nil {
		t.Fatalf("空字符串应直连: %v", err)
	}
	if trimmed != "" {
		t.Errorf("trimmed 应为空: got %q", trimmed)
	}
	if parsed != nil {
		t.Errorf("parsed 应为 nil: got %v", parsed)
	}
}

func TestParse_空白字符串直连(t *testing.T) {
	trimmed, parsed, err := Parse("   ")
	if err != nil {
		t.Fatalf("空白字符串应直连: %v", err)
	}
	if trimmed != "" {
		t.Errorf("trimmed 应为空: got %q", trimmed)
	}
	if parsed != nil {
		t.Errorf("parsed 应为 nil: got %v", parsed)
	}
}

func TestParse_有效HTTP代理(t *testing.T) {
	trimmed, parsed, err := Parse("http://proxy.example.com:8080")
	if err != nil {
		t.Fatalf("有效 HTTP 代理应成功: %v", err)
	}
	if trimmed != "http://proxy.example.com:8080" {
		t.Errorf("trimmed 不匹配: got %q", trimmed)
	}
	if parsed == nil {
		t.Fatal("parsed 不应为 nil")
	}
	if parsed.Host != "proxy.example.com:8080" {
		t.Errorf("Host 不匹配: got %q", parsed.Host)
	}
}

func TestParse_有效HTTPS代理(t *testing.T) {
	_, parsed, err := Parse("https://proxy.example.com:443")
	if err != nil {
		t.Fatalf("有效 HTTPS 代理应成功: %v", err)
	}
	if parsed.Scheme != "https" {
		t.Errorf("Scheme 不匹配: got %q", parsed.Scheme)
	}
}

func TestParse_有效SOCKS5代理_自动升级为SOCKS5H(t *testing.T) {
	trimmed, parsed, err := Parse("socks5://127.0.0.1:1080")
	if err != nil {
		t.Fatalf("有效 SOCKS5 代理应成功: %v", err)
	}
	// socks5 自动升级为 socks5h，确保 DNS 由代理端解析
	if trimmed != "socks5h://127.0.0.1:1080" {
		t.Errorf("trimmed 应升级为 socks5h: got %q", trimmed)
	}
	if parsed.Scheme != "socks5h" {
		t.Errorf("Scheme 应升级为 socks5h: got %q", parsed.Scheme)
	}
}

func TestParse_无效URL(t *testing.T) {
	_, _, err := Parse("://invalid")
	if err == nil {
		t.Fatal("无效 URL 应返回错误")
	}
	if !strings.Contains(err.Error(), "invalid proxy URL") {
		t.Errorf("错误信息应包含 'invalid proxy URL': got %s", err.Error())
	}
}

func TestParse_缺少Host(t *testing.T) {
	_, _, err := Parse("http://")
	if err == nil {
		t.Fatal("缺少 host 应返回错误")
	}
	if !strings.Contains(err.Error(), "missing host") {
		t.Errorf("错误信息应包含 'missing host': got %s", err.Error())
	}
}

func TestParse_不支持的Scheme(t *testing.T) {
	_, _, err := Parse("ftp://proxy.example.com:21")
	if err == nil {
		t.Fatal("不支持的 scheme 应返回错误")
	}
	if !strings.Contains(err.Error(), "unsupported proxy scheme") {
		t.Errorf("错误信息应包含 'unsupported proxy scheme': got %s", err.Error())
	}
}

func TestParse_含密码URL脱敏(t *testing.T) {
	// 场景 1: 带密码的 socks5 URL 应成功解析并升级为 socks5h
	trimmed, parsed, err := Parse("socks5://user:secret_password@proxy.local:1080")
	if err != nil {
		t.Fatalf("含密码的有效 URL 应成功: %v", err)
	}
	if trimmed == "" || parsed == nil {
		t.Fatal("应返回非空结果")
	}
	if parsed.Scheme != "socks5h" {
		t.Errorf("Scheme 应升级为 socks5h: got %q", parsed.Scheme)
	}
	if !strings.HasPrefix(trimmed, "socks5h://") {
		t.Errorf("trimmed 应以 socks5h:// 开头: got %q", trimmed)
	}
	if parsed.User == nil {
		t.Error("升级后应保留 UserInfo")
	}

	// 场景 2: 带密码但缺少 host（触发 Redacted 脱敏路径）
	_, _, err = Parse("http://user:secret_password@:0/")
	if err == nil {
		t.Fatal("缺少 host 应返回错误")
	}
	if strings.Contains(err.Error(), "secret_password") {
		t.Error("错误信息不应包含明文密码")
	}
	if !strings.Contains(err.Error(), "missing host") {
		t.Errorf("错误信息应包含 'missing host': got %s", err.Error())
	}
}

func TestParse_带空白的有效URL(t *testing.T) {
	trimmed, parsed, err := Parse("  http://proxy.example.com:8080  ")
	if err != nil {
		t.Fatalf("带空白的有效 URL 应成功: %v", err)
	}
	if trimmed != "http://proxy.example.com:8080" {
		t.Errorf("trimmed 应去除空白: got %q", trimmed)
	}
	if parsed == nil {
		t.Fatal("parsed 不应为 nil")
	}
}

func TestParse_Scheme大小写不敏感(t *testing.T) {
	// 大写 SOCKS5 应被接受并升级为 socks5h
	trimmed, parsed, err := Parse("SOCKS5://proxy.example.com:1080")
	if err != nil {
		t.Fatalf("大写 SOCKS5 应被接受: %v", err)
	}
	if parsed.Scheme != "socks5h" {
		t.Errorf("大写 SOCKS5 Scheme 应升级为 socks5h: got %q", parsed.Scheme)
	}
	if !strings.HasPrefix(trimmed, "socks5h://") {
		t.Errorf("大写 SOCKS5 trimmed 应升级为 socks5h://: got %q", trimmed)
	}

	// 大写 HTTP 应被接受（不变）
	_, _, err = Parse("HTTP://proxy.example.com:8080")
	if err != nil {
		t.Fatalf("大写 HTTP 应被接受: %v", err)
	}
}

func TestParse_带认证的有效代理(t *testing.T) {
	trimmed, parsed, err := Parse("http://user:pass@proxy.example.com:8080")
	if err != nil {
		t.Fatalf("带认证的代理 URL 应成功: %v", err)
	}
	if parsed.User == nil {
		t.Error("应保留 UserInfo")
	}
	if trimmed != "http://user:pass@proxy.example.com:8080" {
		t.Errorf("trimmed 不匹配: got %q", trimmed)
	}
}

func TestParse_IPv6地址(t *testing.T) {
	trimmed, parsed, err := Parse("http://[::1]:8080")
	if err != nil {
		t.Fatalf("IPv6 代理 URL 应成功: %v", err)
	}
	if parsed.Hostname() != "::1" {
		t.Errorf("Hostname 不匹配: got %q", parsed.Hostname())
	}
	if trimmed != "http://[::1]:8080" {
		t.Errorf("trimmed 不匹配: got %q", trimmed)
	}
}

func TestParse_SOCKS5H保持不变(t *testing.T) {
	trimmed, parsed, err := Parse("socks5h://proxy.local:1080")
	if err != nil {
		t.Fatalf("有效 SOCKS5H 代理应成功: %v", err)
	}
	// socks5h 不需要升级，应保持原样
	if trimmed != "socks5h://proxy.local:1080" {
		t.Errorf("trimmed 不应变化: got %q", trimmed)
	}
	if parsed.Scheme != "socks5h" {
		t.Errorf("Scheme 应保持 socks5h: got %q", parsed.Scheme)
	}
}

func TestParse_无Scheme裸地址(t *testing.T) {
	// 无 scheme 的裸地址，Go url.Parse 将其视为 path，Host 为空
	_, _, err := Parse("proxy.example.com:8080")
	if err == nil {
		t.Fatal("无 scheme 的裸地址应返回错误")
	}
}

func TestParse_Shadowsocks(t *testing.T) {
	t.Run("plaintext SIP002 style", func(t *testing.T) {
		trimmed, parsed, err := Parse("ss://AES-256-GCM:secret%3Apass@proxy.example.com:8388#my-node")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if parsed.Scheme != "ss" || parsed.Host != "proxy.example.com:8388" {
			t.Fatalf("unexpected parsed url: %v", parsed)
		}
		if parsed.User.Username() != "aes-256-gcm" {
			t.Fatalf("method not normalized: got %q", parsed.User.Username())
		}
		pass, ok := parsed.User.Password()
		if !ok || pass != "secret:pass" {
			t.Fatalf("password mismatch: got %q (%v)", pass, ok)
		}
		if strings.Contains(trimmed, "#") {
			t.Fatalf("fragment should be stripped: %q", trimmed)
		}
	})

	t.Run("SIP002 base64 userinfo", func(t *testing.T) {
		userinfo := base64.RawURLEncoding.EncodeToString([]byte("chacha20-ietf-poly1305:p@ss:word"))
		trimmed, parsed, err := Parse("ss://" + userinfo + "@[2001:db8::1]:8388#node")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if parsed.Hostname() != "2001:db8::1" || parsed.Port() != "8388" {
			t.Fatalf("unexpected host/port: %q %q", parsed.Hostname(), parsed.Port())
		}
		if parsed.User.Username() != "chacha20-ietf-poly1305" {
			t.Fatalf("unexpected method: %q", parsed.User.Username())
		}
		pass, _ := parsed.User.Password()
		if pass != "p@ss:word" {
			t.Fatalf("unexpected password: %q", pass)
		}
		if !strings.HasPrefix(trimmed, "ss://") {
			t.Fatalf("unexpected trimmed: %q", trimmed)
		}
	})

	t.Run("legacy full base64", func(t *testing.T) {
		raw := base64.RawURLEncoding.EncodeToString([]byte("aes-128-gcm:legacy-pass@1.2.3.4:8388"))
		_, parsed, err := Parse("ss://" + raw + "#legacy")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if parsed.Host != "1.2.3.4:8388" || parsed.User.Username() != "aes-128-gcm" {
			t.Fatalf("unexpected parsed result: %v", parsed)
		}
		pass, _ := parsed.User.Password()
		if pass != "legacy-pass" {
			t.Fatalf("unexpected password: %q", pass)
		}
	})

	t.Run("none method without password", func(t *testing.T) {
		trimmed, parsed, err := Parse("ss://none@127.0.0.1:8388")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if parsed.User.Username() != "none" || trimmed != "ss://none@127.0.0.1:8388" {
			t.Fatalf("unexpected result: trimmed=%q parsed=%v", trimmed, parsed)
		}
	})

	t.Run("ss-2022 valid single and multi-user PSKs", func(t *testing.T) {
		psk16 := base64.StdEncoding.EncodeToString(make([]byte, 16))
		psk32 := base64.StdEncoding.EncodeToString(make([]byte, 32))
		if _, _, err := Parse("ss://2022-blake3-aes-128-gcm:" + psk16 + "@127.0.0.1:8388"); err != nil {
			t.Fatalf("expected valid 128-bit SS-2022 key, got: %v", err)
		}
		if _, _, err := Parse("ss://2022-blake3-aes-256-gcm:" + psk32 + ":" + psk32 + "@127.0.0.1:8388"); err != nil {
			t.Fatalf("expected valid multi-user 256-bit SS-2022 key, got: %v", err)
		}
	})

	t.Run("rejects plugin, unsupported cipher, bad 2022 key, and redacts password", func(t *testing.T) {
		if _, _, err := Parse("ss://aes-256-gcm:secret@127.0.0.1:8388/?plugin=obfs-local"); err == nil || !strings.Contains(err.Error(), "plugin") {
			t.Fatalf("expected plugin error, got: %v", err)
		}
		if _, _, err := Parse("ss://aes-256-cfb8:secret@127.0.0.1:8388"); err == nil || strings.Contains(err.Error(), "secret") {
			t.Fatalf("expected unsupported cipher error without password leak, got: %v", err)
		}
		shortKey := base64.StdEncoding.EncodeToString([]byte("short-secret"))
		if _, _, err := Parse("ss://2022-blake3-aes-256-gcm:" + shortKey + "@127.0.0.1:8388"); err == nil || strings.Contains(err.Error(), shortKey) {
			t.Fatalf("expected invalid SS-2022 length error without key leak, got: %v", err)
		}
		psk32 := base64.StdEncoding.EncodeToString(make([]byte, 32))
		if _, _, err := Parse("ss://2022-blake3-chacha20-poly1305:" + psk32 + ":" + psk32 + "@127.0.0.1:8388"); err == nil {
			t.Fatal("expected multi-user chacha20-poly1305 SS-2022 to be rejected")
		}
	})
}
