package upstreambrand

import "testing"

func TestUpstreamBrandLifecycle(t *testing.T) {
	t.Cleanup(func() {
		SetResolver(nil)
		Set("")
	})

	if got := Set(""); got != Default {
		t.Fatalf("Set empty = %q, want %q", got, Default)
	}
	if got := Get(); got != Default {
		t.Fatalf("Get default = %q, want %q", got, Default)
	}
	if got := DisplayName(); got != "Sub2API" {
		t.Fatalf("DisplayName default = %q, want Sub2API", got)
	}

	if got := Set("  my-proxy_01  "); got != "my-proxy_01" {
		t.Fatalf("Set custom = %q, want my-proxy_01", got)
	}
	if got := Get(); got != "my-proxy_01" {
		t.Fatalf("Get custom = %q, want my-proxy_01", got)
	}
	if got := DisplayName(); got != "my-proxy_01" {
		t.Fatalf("DisplayName custom = %q, want my-proxy_01", got)
	}

	// 非法值回退到默认值
	if got := Set("123bad"); got != Default {
		t.Fatalf("Set invalid = %q, want %q", got, Default)
	}

	// Resolver 优先级高于回退值，空值回退到 Default
	current := "edge_gw"
	SetResolver(func() string { return current })
	if got := Get(); got != "edge_gw" {
		t.Fatalf("Get from resolver = %q, want edge_gw", got)
	}
	if got := DisplayName(); got != "edge_gw" {
		t.Fatalf("DisplayName from resolver = %q, want edge_gw", got)
	}
	current = ""
	if got := Get(); got != Default {
		t.Fatalf("Get from empty resolver = %q, want %q", got, Default)
	}
}

func TestValidate(t *testing.T) {
	valid := []string{"", "   ", "sub2api", "MyGateway", "gw_1-a", "a"}
	for _, v := range valid {
		if err := Validate(v); err != nil {
			t.Errorf("Validate(%q) unexpected error: %v", v, err)
		}
	}

	invalid := []string{
		"1abc",
		"-abc",
		"_abc",
		"bad space",
		"bad/slash",
		"bad<tag>",
		"中文标识",
		"a12345678901234567890123456789012", // 33 chars
	}
	for _, v := range invalid {
		if err := Validate(v); err == nil {
			t.Errorf("Validate(%q) expected error, got nil", v)
		}
	}
}
