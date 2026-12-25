package service

import (
	"context"
	"math/rand/v2"
	"strings"
	"testing"
	"time"
)

func TestExtractSVGAndRenderPNG(t *testing.T) {
	raw := "Here is your SVG:\n```svg\n<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 200 150\"><rect width=\"200\" height=\"150\" fill=\"#f4f4f5\"/><circle cx=\"60\" cy=\"110\" r=\"24\" fill=\"none\" stroke=\"#18181b\" stroke-width=\"4\"/><circle cx=\"140\" cy=\"110\" r=\"24\" fill=\"none\" stroke=\"#18181b\" stroke-width=\"4\"/></svg>\n```"
	svg := ExtractSVG(raw)
	if !strings.HasPrefix(svg, "<svg") || !strings.HasSuffix(svg, "</svg>") {
		t.Fatalf("expected valid svg extraction, got %q", svg)
	}

	pngURL, err := RenderSVGToPNGDataURL(svg, 400, 300)
	if err != nil {
		t.Fatalf("RenderSVGToPNGDataURL failed: %v", err)
	}
	if !strings.HasPrefix(pngURL, "data:image/png;base64,") {
		t.Fatalf("expected png data url, got prefix %.40s", pngURL)
	}
}

func TestParseJudgeVerdictJSON(t *testing.T) {
	t.Run("supports reson spelling", func(t *testing.T) {
		v, err := parseJudgeVerdictJSON(`{"disable": true, "reson": "图像空白且缺少自行车"}`)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !v.Disable || v.Reason != "图像空白且缺少自行车" {
			t.Fatalf("unexpected verdict: %+v", v)
		}
	})

	t.Run("supports markdown fenced reason", func(t *testing.T) {
		v, err := parseJudgeVerdictJSON("```json\n{\"disable\": false, \"reason\": \"鹈鹕轮廓清晰\"}\n```")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if v.Disable || v.Reason != "鹈鹕轮廓清晰" {
			t.Fatalf("unexpected verdict: %+v", v)
		}
	})
}

func TestSelectWeightedAccountsPrefersUntested(t *testing.T) {
	now := time.Now()
	recent := now.Add(-10 * time.Minute)
	accounts := []*Account{
		{ID: 1, Name: "tested-often"},
		{ID: 2, Name: "never-tested"},
	}
	stats := map[int64]PelicanAccountSampleStat{
		1: {AccountID: 1, LastTested: &recent, RecentCount: 5},
	}

	rng := rand.New(rand.NewPCG(42, 99))
	pickedUntested := 0
	const trials = 500
	for i := 0; i < trials; i++ {
		res := SelectWeightedAccounts(accounts, stats, 1, now, rng)
		if len(res) != 1 {
			t.Fatalf("expected 1 account, got %d", len(res))
		}
		if res[0].ID == 2 {
			pickedUntested++
		}
	}
	if pickedUntested < 450 {
		t.Fatalf("expected untested account to be strongly preferred, got %d/%d", pickedUntested, trials)
	}
}

func TestComputePelicanJitteredDelayBounds(t *testing.T) {
	rng := rand.New(rand.NewPCG(7, 13))
	minExpected := 96 * time.Minute
	maxExpected := 144 * time.Minute
	for i := 0; i < 100; i++ {
		d := ComputePelicanJitteredDelay(120, 20, rng)
		if d < minExpected || d > maxExpected {
			t.Fatalf("delay %v out of bounds [%v, %v]", d, minExpected, maxExpected)
		}
	}
}

func TestIsPelicanEligibleAccount(t *testing.T) {
	now := time.Now()
	future := now.Add(30 * time.Minute)
	past := now.Add(-30 * time.Minute)
	ctx := context.Background()

	cases := []struct {
		name string
		acc  *Account
		want bool
	}{
		{
			name: "healthy active schedulable account",
			acc:  &Account{ID: 1, Status: StatusActive, Schedulable: true},
			want: true,
		},
		{
			name: "disabled account excluded",
			acc:  &Account{ID: 2, Status: StatusDisabled, Schedulable: true},
			want: false,
		},
		{
			name: "error account excluded",
			acc:  &Account{ID: 3, Status: StatusError, Schedulable: true},
			want: false,
		},
		{
			name: "unschedulable account excluded",
			acc:  &Account{ID: 4, Status: StatusActive, Schedulable: false},
			want: false,
		},
		{
			name: "rate limited account excluded",
			acc:  &Account{ID: 5, Status: StatusActive, Schedulable: true, RateLimitResetAt: &future},
			want: false,
		},
		{
			name: "overloaded account excluded",
			acc:  &Account{ID: 6, Status: StatusActive, Schedulable: true, OverloadUntil: &future},
			want: false,
		},
		{
			name: "temp unschedulable account excluded",
			acc:  &Account{ID: 7, Status: StatusActive, Schedulable: true, TempUnschedulableUntil: &future},
			want: false,
		},
		{
			name: "expired account excluded",
			acc:  &Account{ID: 8, Status: StatusActive, Schedulable: true, ExpiresAt: &past},
			want: false,
		},
		{
			name: "7d oauth quota 100% before reset excluded",
			acc: &Account{
				ID:          9,
				Status:      StatusActive,
				Schedulable: true,
				Extra: map[string]any{
					"codex_7d_used_percent": float64(100),
					"codex_7d_reset_at":     future.Format(time.RFC3339),
				},
			},
			want: false,
		},
		{
			name: "7d oauth quota 100% after reset allowed",
			acc: &Account{
				ID:          10,
				Status:      StatusActive,
				Schedulable: true,
				Extra: map[string]any{
					"codex_7d_used_percent": float64(100),
					"codex_7d_reset_at":     past.Format(time.RFC3339),
				},
			},
			want: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isPelicanEligibleAccount(ctx, tc.acc, "gpt-5.3-codex", now); got != tc.want {
				t.Fatalf("isPelicanEligibleAccount() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestEvaluatePelicanWithJudgeRejectsEmptyCandidate(t *testing.T) {
	cfg := &PelicanJudgeConfig{
		BaseURL:        "https://api.example.com/v1",
		APIKey:         "sk-test",
		Model:          "gpt-5.2",
		ReferenceImage: "data:image/png;base64,iVBORw0KGgo=",
	}
	_, err := EvaluatePelicanWithJudge(context.Background(), nil, cfg, "", "")
	if err == nil || !strings.Contains(err.Error(), "no candidate SVG or screenshot") {
		t.Fatalf("expected error rejecting empty candidate, got %v", err)
	}
}

func TestCreateOpenAITestPayloadWithOptions(t *testing.T) {
	payload := createOpenAITestPayloadWithOptions("gpt-5.3-codex", true, "生成一个 SVG", AccountTestOptions{
		MaxOutputTokens: 8192,
		ReasoningEffort: "low",
	})
	if got := payload["max_output_tokens"]; got != 8192 {
		t.Fatalf("expected max_output_tokens=8192, got %v", got)
	}
	reasoning, ok := payload["reasoning"].(map[string]any)
	if !ok || reasoning["effort"] != "low" {
		t.Fatalf("expected reasoning.effort=low, got %v", payload["reasoning"])
	}
	input, ok := payload["input"].([]map[string]any)
	if !ok || len(input) == 0 {
		t.Fatalf("expected non-empty input")
	}
	content, ok := input[0]["content"].([]map[string]any)
	if !ok || len(content) == 0 || content[0]["text"] != "生成一个 SVG" {
		t.Fatalf("expected custom prompt in input, got %v", input[0]["content"])
	}
}

func TestEvaluateCialloOutput(t *testing.T) {
	// Default rules allow both ★ and ☆ variants.
	disable, reason := EvaluateCialloOutput("你好呀！Ciallo～(∠・ω< )⌒★ 很高兴见到你！", "")
	if disable || reason != PelicanCialloPassReason {
		t.Fatalf("expected pass for exact Ciallo ★ output, got disable=%v reason=%q", disable, reason)
	}

	disable, reason = EvaluateCialloOutput("Ciallo～(∠・ω< )⌒☆", "")
	if disable || reason != PelicanCialloPassReason {
		t.Fatalf("expected pass for exact Ciallo ☆ output, got disable=%v reason=%q", disable, reason)
	}

	disable, reason = EvaluateCialloOutput("Ciallo~(∠・ω< )⌒★", "")
	if !disable || reason != PelicanCialloFailReason {
		t.Fatalf("expected fail for mismatched tilde under default rules, got disable=%v reason=%q", disable, reason)
	}

	disable, reason = EvaluateCialloOutput("Hello!", "")
	if !disable || reason != PelicanCialloFailReason {
		t.Fatalf("expected fail for missing Ciallo, got disable=%v reason=%q", disable, reason)
	}

	// Custom rules: lines are OR, semicolons (; or ；) within a line are AND.
	customRules := "Ciallo; ⌒☆\n你好；世界\n"
	disable, reason = EvaluateCialloOutput("Ciallo~(∠・ω< )⌒☆", customRules)
	if disable || reason != PelicanCialloPassReason {
		t.Fatalf("expected pass when all AND parts in line 1 match, got disable=%v reason=%q", disable, reason)
	}

	disable, reason = EvaluateCialloOutput("你好，这是一个美丽的世界！", customRules)
	if disable || reason != PelicanCialloPassReason {
		t.Fatalf("expected pass when all AND parts in line 2 match (Chinese semicolon), got disable=%v reason=%q", disable, reason)
	}

	disable, reason = EvaluateCialloOutput("Ciallo~(∠・ω< )⌒★", customRules)
	if !disable || reason != PelicanCialloFailReason {
		t.Fatalf("expected fail when only partial AND condition matches, got disable=%v reason=%q", disable, reason)
	}

	disable, reason = EvaluateCialloOutput("你好！", customRules)
	if !disable || reason != PelicanCialloFailReason {
		t.Fatalf("expected fail when second AND condition in line 2 is missing, got disable=%v reason=%q", disable, reason)
	}

	// Empty/degenerate rules fall back to defaults.
	disable, reason = EvaluateCialloOutput("Ciallo～(∠・ω< )⌒☆", "  ; ； \n\n")
	if disable || reason != PelicanCialloPassReason {
		t.Fatalf("expected fallback to default rules when rules have no valid clauses, got disable=%v reason=%q", disable, reason)
	}
}
