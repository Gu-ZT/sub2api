package service

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/apicompat"
	"github.com/Wei-Shaw/sub2api/internal/pkg/upstreambrand"
	"github.com/Wei-Shaw/sub2api/internal/pkg/xai"
)

func TestUpstreamBrandAppliedToOutboundArtifacts(t *testing.T) {
	t.Cleanup(func() {
		upstreambrand.SetResolver(nil)
		upstreambrand.Set("")
	})

	upstreambrand.SetResolver(nil)
	upstreambrand.Set("mygw")

	// 1. Codex reserved python tool alias
	reqBody := map[string]any{
		"tools": []any{
			map[string]any{"type": "function", "name": "python"},
		},
	}
	reverse, changed, err := aliasOpenAIOAuthReservedToolNames(reqBody)
	if err != nil {
		t.Fatalf("aliasOpenAIOAuthReservedToolNames error: %v", err)
	}
	if !changed {
		t.Fatalf("expected tool name to be aliased")
	}
	if reverse["python__mygw"] != "python" {
		t.Fatalf("reverse map = %#v, want python__mygw -> python", reverse)
	}
	tools := reqBody["tools"].([]any)
	if got := tools[0].(map[string]any)["name"]; got != "python__mygw" {
		t.Fatalf("aliased tool name = %v, want python__mygw", got)
	}

	// 2. Codex image generation bridge instructions
	imgBody := map[string]any{
		"model": "gpt-5.4",
		"tools": []any{
			map[string]any{"type": "image_generation"},
		},
	}
	if !applyCodexImageGenerationBridgeInstructions(imgBody) {
		t.Fatalf("expected image generation bridge instructions to be applied")
	}
	imgInstr, _ := imgBody["instructions"].(string)
	if !strings.Contains(imgInstr, "<mygw-codex-image-generation>") || strings.Contains(imgInstr, "sub2api") {
		t.Fatalf("unexpected image generation bridge instructions: %q", imgInstr)
	}

	// 3. Codex spark image unsupported instructions
	sparkBody := map[string]any{
		"model": "gpt-5.3-codex-spark",
	}
	if !applyCodexSparkImageUnsupportedInstructions(sparkBody) {
		t.Fatalf("expected spark image unsupported instructions to be applied")
	}
	sparkInstr, _ := sparkBody["instructions"].(string)
	if !strings.Contains(sparkInstr, "<mygw-codex-spark-image-unsupported>") || strings.Contains(sparkInstr, "sub2api") {
		t.Fatalf("unexpected spark instructions: %q", sparkInstr)
	}

	// 4. OpenAI compat Claude Code todo guard + detection
	inputJSON, _ := json.Marshal([]apicompat.ResponsesInputItem{{
		Type: "message",
		Role: "user",
	}})
	respReq := &apicompat.ResponsesRequest{Input: inputJSON}
	if !appendOpenAICompatClaudeCodeTodoGuard(respReq) {
		t.Fatalf("expected todo guard to be appended")
	}
	var parsedItems []apicompat.ResponsesInputItem
	if err := json.Unmarshal(respReq.Input, &parsedItems); err != nil || len(parsedItems) == 0 {
		t.Fatalf("failed to unmarshal todo guard input: %v", err)
	}
	var guardParts []apicompat.ResponsesContentPart
	if err := json.Unmarshal(parsedItems[0].Content, &guardParts); err != nil || len(guardParts) == 0 {
		t.Fatalf("failed to unmarshal guard content: %v", err)
	}
	if !strings.Contains(guardParts[0].Text, "<mygw-claude-code-todo-guard>") || strings.Contains(guardParts[0].Text, "sub2api") {
		t.Fatalf("unexpected todo guard text: %q", guardParts[0].Text)
	}
	if !isOpenAICompatMessagesBridgeBody([]byte(`{"input":[{"type":"message","role":"developer","content":[{"type":"input_text","text":"<mygw-claude-code-todo-guard>"}]}]}`)) {
		t.Fatalf("expected custom todo guard marker to be recognized by bridge detector")
	}

	// 5. Vertex batch display name
	if got := vertexBatchDisplayName(BatchImageInput{BatchID: "b1"}); got != "mygw-b1" {
		t.Fatalf("vertexBatchDisplayName(b1) = %q, want mygw-b1", got)
	}
	if got := vertexBatchDisplayName(BatchImageInput{}); got != "mygw-image-batch" {
		t.Fatalf("vertexBatchDisplayName(empty) = %q, want mygw-image-batch", got)
	}

	// 6. xAI OAuth authorize URL referrer
	authURL, err := xai.BuildAuthorizationURL("state1", "challenge1", "https://example.com/cb", "nonce1")
	if err != nil {
		t.Fatalf("BuildAuthorizationURL error: %v", err)
	}
	if !strings.Contains(authURL, "referrer=mygw") || strings.Contains(authURL, "sub2api") {
		t.Fatalf("unexpected xAI authorize URL: %q", authURL)
	}
}

func TestSettingServiceUpstreamBrandTag(t *testing.T) {
	t.Cleanup(func() {
		upstreambrand.SetResolver(nil)
		upstreambrand.Set("")
	})

	repo := &inMemorySettingRepo{values: map[string]string{}}
	svc := NewSettingService(repo, nil)
	ctx := context.Background()

	if got := svc.GetUpstreamBrandTag(ctx); got != upstreambrand.Default {
		t.Fatalf("default GetUpstreamBrandTag = %q, want %q", got, upstreambrand.Default)
	}

	repo.values[SettingKeyUpstreamBrandTag] = "custom_gw"
	// 清除缓存模拟冷读
	svc.upstreamBrandTagCache.Store((*cachedUpstreamBrandTag)(nil))
	if got := svc.GetUpstreamBrandTag(ctx); got != "custom_gw" {
		t.Fatalf("stored GetUpstreamBrandTag = %q, want custom_gw", got)
	}
}

type inMemorySettingRepo struct {
	values map[string]string
}

func (r *inMemorySettingRepo) Get(_ context.Context, key string) (*Setting, error) {
	v, ok := r.values[key]
	if !ok {
		return nil, ErrSettingNotFound
	}
	return &Setting{Key: key, Value: v}, nil
}

func (r *inMemorySettingRepo) GetValue(_ context.Context, key string) (string, error) {
	v, ok := r.values[key]
	if !ok {
		return "", ErrSettingNotFound
	}
	return v, nil
}

func (r *inMemorySettingRepo) Set(_ context.Context, key, value string) error {
	r.values[key] = value
	return nil
}

func (r *inMemorySettingRepo) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		if v, ok := r.values[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}

func (r *inMemorySettingRepo) SetMultiple(_ context.Context, settings map[string]string) error {
	for k, v := range settings {
		r.values[k] = v
	}
	return nil
}

func (r *inMemorySettingRepo) GetAll(_ context.Context) (map[string]string, error) {
	out := make(map[string]string, len(r.values))
	for k, v := range r.values {
		out[k] = v
	}
	return out, nil
}

func (r *inMemorySettingRepo) Delete(_ context.Context, key string) error {
	delete(r.values, key)
	return nil
}
