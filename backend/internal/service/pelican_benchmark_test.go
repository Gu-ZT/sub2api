package service

import (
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
