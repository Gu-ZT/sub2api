package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

var (
	svgTagRegexp     = regexp.MustCompile(`(?is)<svg\b[^>]*>.*?</svg>`)
	jsonFenceRegexp  = regexp.MustCompile("(?is)```(?:json)?\\s*(\\{.*?\\})\\s*```")
	jsonObjectRegexp = regexp.MustCompile(`(?is)\{[^{}]*"disable"\s*:[^{}]*\}`)
)

// ExtractSVG extracts the first <svg>...</svg> block from an LLM response.
func ExtractSVG(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if match := svgTagRegexp.FindString(trimmed); match != "" {
		return strings.TrimSpace(match)
	}
	return ""
}

// RenderSVGToPNGDataURL rasterizes an SVG document into a PNG data URL using pure Go (no CGO).
func RenderSVGToPNGDataURL(svgText string, width, height int) (string, error) {
	if strings.TrimSpace(svgText) == "" {
		return "", fmt.Errorf("empty svg content")
	}
	if width <= 0 {
		width = 800
	}
	if height <= 0 {
		height = 600
	}

	icon, err := oksvg.ReadIconStream(strings.NewReader(svgText))
	if err != nil {
		return "", fmt.Errorf("parse svg: %w", err)
	}

	icon.SetTarget(0, 0, float64(width), float64(height))
	rgba := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(rgba, rgba.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)

	scanner := rasterx.NewScannerGV(width, height, rgba, rgba.Bounds())
	raster := rasterx.NewDasher(width, height, scanner)
	icon.Draw(raster, 1.0)

	var buf bytes.Buffer
	if err := png.Encode(&buf, rgba); err != nil {
		return "", fmt.Errorf("encode png: %w", err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

// PelicanJudgeVerdict is the structured JSON verdict returned by the judge model.
type PelicanJudgeVerdict struct {
	Disable bool   `json:"disable"`
	Reason  string `json:"reason"`
}

func resolveResponsesEndpoint(baseURL string) string {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if base == "" {
		return ""
	}
	if strings.HasSuffix(base, "/responses") {
		return base
	}
	if strings.HasSuffix(base, "/v1") {
		return base + "/responses"
	}
	return base + "/v1/responses"
}

func parseJudgeVerdictJSON(text string) (*PelicanJudgeVerdict, error) {
	candidate := strings.TrimSpace(text)
	if candidate == "" {
		return nil, fmt.Errorf("empty judge response")
	}
	if m := jsonFenceRegexp.FindStringSubmatch(candidate); len(m) > 1 {
		candidate = strings.TrimSpace(m[1])
	}

	tryUnmarshal := func(raw string) (*PelicanJudgeVerdict, bool) {
		var payload struct {
			Disable *bool  `json:"disable"`
			Reason  string `json:"reason"`
			Reson   string `json:"reson"`
		}
		if err := json.Unmarshal([]byte(raw), &payload); err != nil || payload.Disable == nil {
			return nil, false
		}
		reason := strings.TrimSpace(payload.Reason)
		if reason == "" {
			reason = strings.TrimSpace(payload.Reson)
		}
		return &PelicanJudgeVerdict{
			Disable: *payload.Disable,
			Reason:  reason,
		}, true
	}

	if v, ok := tryUnmarshal(candidate); ok {
		return v, nil
	}
	if m := jsonObjectRegexp.FindString(candidate); m != "" {
		if v, ok := tryUnmarshal(m); ok {
			return v, nil
		}
	}
	return nil, fmt.Errorf("judge output is not valid verdict JSON: %.200s", candidate)
}

func extractResponsesOutputText(body []byte) string {
	var resp struct {
		OutputText string `json:"output_text"`
		Output     []struct {
			Type    string `json:"type"`
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"output"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return ""
	}
	if strings.TrimSpace(resp.OutputText) != "" {
		return resp.OutputText
	}
	var sb strings.Builder
	for _, out := range resp.Output {
		for _, c := range out.Content {
			if c.Text != "" {
				if sb.Len() > 0 {
					sb.WriteString("\n")
				}
				sb.WriteString(c.Text)
			}
		}
	}
	return sb.String()
}

// EvaluatePelicanWithJudge calls the globally configured judge model using OpenAI Responses API
// (128k context cap, max_output_tokens=2048) with the reference image and rendered SVG screenshot.
func EvaluatePelicanWithJudge(
	ctx context.Context,
	client *http.Client,
	cfg *PelicanJudgeConfig,
	screenshotDataURL string,
	svgText string,
) (*PelicanJudgeVerdict, error) {
	if cfg == nil || strings.TrimSpace(cfg.BaseURL) == "" || strings.TrimSpace(cfg.APIKey) == "" || strings.TrimSpace(cfg.Model) == "" {
		return nil, fmt.Errorf("pelican judge config incomplete")
	}
	endpoint := resolveResponsesEndpoint(cfg.BaseURL)
	if endpoint == "" {
		return nil, fmt.Errorf("invalid judge base_url")
	}
	if client == nil {
		client = &http.Client{Timeout: 60 * time.Second}
	}

	instructions := strings.TrimSpace(cfg.JudgePrompt)
	if instructions == "" {
		instructions = strings.TrimSpace(DefaultPelicanJudgePrompt)
	}

	userContent := make([]map[string]any, 0, 4)
	promptText := "请评估下方待测模型的 SVG 渲染截图（如有参考图请一并对比参考），仅返回 JSON。"
	if screenshotDataURL == "" && svgText != "" {
		snippet := svgText
		if len(snippet) > PelicanJudgeMaxContextChars/2 {
			snippet = snippet[:PelicanJudgeMaxContextChars/2]
		}
		promptText += "\n\n（注意：SVG 未能渲染为 PNG，以下为原始 SVG 代码供评估）：\n" + snippet
	}
	userContent = append(userContent, map[string]any{
		"type": "input_text",
		"text": promptText,
	})

	if refImg := strings.TrimSpace(cfg.ReferenceImage); refImg != "" {
		userContent = append(userContent, map[string]any{
			"type":      "input_image",
			"image_url": refImg,
		})
	}
	if strings.TrimSpace(screenshotDataURL) != "" {
		userContent = append(userContent, map[string]any{
			"type":      "input_image",
			"image_url": screenshotDataURL,
		})
	}

	reqBody := map[string]any{
		"model":             cfg.Model,
		"instructions":      instructions,
		"max_output_tokens": PelicanJudgeMaxOutputTokens,
		"input": []map[string]any{
			{
				"role":    "user",
				"content": userContent,
			},
		},
		"text": map[string]any{
			"format": map[string]any{
				"type": "json_object",
			},
		},
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal judge request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("create judge request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(cfg.APIKey))

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call judge api: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("read judge response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("judge api status %d: %.300s", resp.StatusCode, string(respBytes))
	}

	outputText := extractResponsesOutputText(respBytes)
	return parseJudgeVerdictJSON(outputText)
}
