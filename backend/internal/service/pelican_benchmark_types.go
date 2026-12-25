package service

import (
	"context"
	"time"
)

const (
	// DefaultPelicanPrompt is the default SVG benchmark prompt.
	DefaultPelicanPrompt = "生成一个 SVG ，内容是一只鹈鹕在骑自行车"

	// DefaultPelicanJudgePrompt is the default judge instruction for OpenAI Responses API.
	DefaultPelicanJudgePrompt = `你是 AI 模型智商/绘图质量评审裁判。
任务：对比参考图与待测模型根据提示词生成的 SVG 渲染截图，判断该账号的模型质量是否明显降智、严重失真、空白/损坏或完全不符合主题。
请只返回一个合法的 JSON 对象，不要包含任何额外的 Markdown 或解释文字，必须包含以下两个字段：
{"disable": false, "reson": "简明中文评价原因", "reason": "简明中文评价原因"}
当作品严重降智、完全不像鹈鹕骑自行车、图像空白或明显损坏时将 disable 设为 true，否则设为 false。`

	// Pelican benchmark modes.
	PelicanModeSVG    = "pelican"
	PelicanModeCiallo = "ciallo"

	// Ciallo benchmark matching target and verdicts.
	PelicanCialloTarget            = "Ciallo～(∠・ω< )⌒★"
	DefaultPelicanCialloPrompt     = "Ciallo"
	DefaultPelicanCialloMatchRules = "Ciallo～(∠・ω< )⌒☆\nCiallo～(∠・ω< )⌒★"
	PelicanCialloPassReason        = "Ciallo～(∠・ω< )⌒★，看来没有降智"
	PelicanCialloFailReason        = "连「Ciallo～(∠・ω< )⌒★」都不会一定是降智了"

	// Pelican global settings keys persisted in settings table.
	SettingKeyPelicanJudgeBaseURL        = "pelican_judge_base_url"
	SettingKeyPelicanJudgeAPIKey         = "pelican_judge_api_key"
	SettingKeyPelicanJudgeModel          = "pelican_judge_model"
	SettingKeyPelicanJudgeRefImage       = "pelican_judge_reference_image"
	SettingKeyPelicanTestPrompt          = "pelican_test_prompt"
	SettingKeyPelicanCialloPrompt        = "pelican_ciallo_prompt"
	SettingKeyPelicanCialloMatchRules    = "pelican_ciallo_match_rules"
	SettingKeyPelicanJudgePrompt         = "pelican_judge_prompt"
	SettingKeyPelicanRetentionPerGroup   = "pelican_retention_per_group"
	SettingKeyPelicanRetentionDays       = "pelican_retention_days"
	SettingKeyPelicanTestContextSize     = "pelican_test_context_size"
	SettingKeyPelicanTestMaxOutputTokens = "pelican_test_max_output_tokens"
	SettingKeyPelicanJudgeContextSize    = "pelican_judge_context_size"
	SettingKeyPelicanJudgeMaxOutput      = "pelican_judge_max_output_tokens"

	DefaultPelicanRetentionPerGroup    = 20
	DefaultPelicanRetentionDays        = 7
	DefaultPelicanIntervalMinutes      = 120
	DefaultPelicanJitterPercent        = 20
	DefaultPelicanSampleCount          = 2
	DefaultPelicanTestContextSize      = 32768
	DefaultPelicanTestMaxOutputTokens  = 8192
	DefaultPelicanJudgeContextSize     = 128000
	DefaultPelicanJudgeMaxOutputTokens = 2048
	PelicanJudgeMaxContextChars        = DefaultPelicanJudgeContextSize
	PelicanJudgeMaxOutputTokens        = DefaultPelicanJudgeMaxOutputTokens
)

// NormalizePelicanMode normalizes a group benchmark mode to "pelican" or "ciallo".
func NormalizePelicanMode(mode string) string {
	if mode == PelicanModeCiallo {
		return PelicanModeCiallo
	}
	return PelicanModeSVG
}

// PelicanJudgeConfig holds the global judge model configuration (OpenAI Responses API).
type PelicanJudgeConfig struct {
	BaseURL              string `json:"base_url"`
	APIKey               string `json:"api_key,omitempty"`
	APIKeyConfigured     bool   `json:"api_key_configured"`
	Model                string `json:"model"`
	ReferenceImage       string `json:"reference_image"`
	TestPrompt           string `json:"test_prompt"`
	CialloPrompt         string `json:"ciallo_prompt"`
	CialloMatchRules     string `json:"ciallo_match_rules"`
	JudgePrompt          string `json:"judge_prompt"`
	RetentionPerGroup    int    `json:"retention_per_group"`
	RetentionDays        int    `json:"retention_days"`
	TestContextSize      int    `json:"test_context_size"`
	TestMaxOutputTokens  int    `json:"test_max_output_tokens"`
	JudgeContextSize     int    `json:"judge_context_size"`
	JudgeMaxOutputTokens int    `json:"judge_max_output_tokens"`
}

// PelicanJudgeConfigUpdate is the admin update payload for global judge config.
type PelicanJudgeConfigUpdate struct {
	BaseURL              *string `json:"base_url"`
	APIKey               *string `json:"api_key"`
	Model                *string `json:"model"`
	ReferenceImage       *string `json:"reference_image"`
	TestPrompt           *string `json:"test_prompt"`
	CialloPrompt         *string `json:"ciallo_prompt"`
	CialloMatchRules     *string `json:"ciallo_match_rules"`
	JudgePrompt          *string `json:"judge_prompt"`
	RetentionPerGroup    *int    `json:"retention_per_group"`
	RetentionDays        *int    `json:"retention_days"`
	TestContextSize      *int    `json:"test_context_size"`
	TestMaxOutputTokens  *int    `json:"test_max_output_tokens"`
	JudgeContextSize     *int    `json:"judge_context_size"`
	JudgeMaxOutputTokens *int    `json:"judge_max_output_tokens"`
}

// PelicanGroupConfig controls scheduled pelican benchmarks for a single group.
type PelicanGroupConfig struct {
	GroupID         int64      `json:"group_id"`
	Enabled         bool       `json:"enabled"`
	Mode            string     `json:"mode"`
	IntervalMinutes int        `json:"interval_minutes"`
	JitterPercent   int        `json:"jitter_percent"`
	SampleCount     int        `json:"sample_count"`
	ModelID         string     `json:"model_id"`
	ReasoningEffort string     `json:"reasoning_effort"`
	LastRunAt       *time.Time `json:"last_run_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// PelicanAccountUsageSnapshot stores OAuth usage metrics captured at test time.
type PelicanAccountUsageSnapshot struct {
	Window5hUsedPercent *float64 `json:"codex_5h_used_percent,omitempty"`
	Window5hResetAt     string   `json:"codex_5h_reset_at,omitempty"`
	Window7dUsedPercent *float64 `json:"codex_7d_used_percent,omitempty"`
	Window7dResetAt     string   `json:"codex_7d_reset_at,omitempty"`
	PlanType            string   `json:"plan_type,omitempty"`
}

// PelicanTestResult is a single stored pelican benchmark run for one account in a group.
type PelicanTestResult struct {
	ID                   int64                        `json:"id"`
	GroupID              int64                        `json:"group_id"`
	AccountID            int64                        `json:"account_id,omitempty"`
	Platform             string                       `json:"platform"`
	Mode                 string                       `json:"mode"`
	ModelID              string                       `json:"model_id"`
	ReasoningEffort      string                       `json:"reasoning_effort,omitempty"`
	SVGContent           string                       `json:"svg_content"`
	RawOutput            string                       `json:"raw_output,omitempty"`
	ScreenshotDataURL    string                       `json:"screenshot_data_url,omitempty"`
	DisableAccount       bool                         `json:"disable"`
	Reason               string                       `json:"reason"`
	Status               string                       `json:"status"`
	ErrorMessage         string                       `json:"error_message,omitempty"`
	DurationMs           int                          `json:"duration_ms"`
	InputTokens          int                          `json:"input_tokens,omitempty"`
	OutputTokens         int                          `json:"output_tokens,omitempty"`
	TotalTokens          int                          `json:"total_tokens,omitempty"`
	AccountName          string                       `json:"account_name,omitempty"`
	AccountEmail         string                       `json:"account_email,omitempty"`
	AccountStatus        string                       `json:"account_status,omitempty"`
	AccountUsageSnapshot *PelicanAccountUsageSnapshot `json:"account_usage,omitempty"`
	CreatedAt            time.Time                    `json:"created_at"`
}

// PelicanAccountSampleStat tracks recent sampling history for weighted decay.
type PelicanAccountSampleStat struct {
	AccountID   int64
	LastTested  *time.Time
	RecentCount int
}

// PelicanShowcaseGroup groups recent pelican results for the frontend showcase page.
type PelicanShowcaseGroup struct {
	GroupID       int64                `json:"group_id"`
	GroupName     string               `json:"group_name"`
	Platform      string               `json:"platform"`
	Mode          string               `json:"mode"`
	Enabled       bool                 `json:"enabled"`
	ItemCount     int                  `json:"item_count"`
	LastUpdatedAt *time.Time           `json:"last_updated_at,omitempty"`
	Items         []*PelicanTestResult `json:"items"`
}

// PelicanShowcaseResponse is returned by GET /api/v1/pelican-showcase.
type PelicanShowcaseResponse struct {
	RetentionPerGroup int                     `json:"retention_per_group"`
	RetentionDays     int                     `json:"retention_days"`
	IsAdmin           bool                    `json:"is_admin"`
	Groups            []*PelicanShowcaseGroup `json:"groups"`
}

// PelicanBenchmarkRepository persists pelican group configs and test results.
type PelicanBenchmarkRepository interface {
	GetGroupConfig(ctx context.Context, groupID int64) (*PelicanGroupConfig, error)
	ListGroupConfigs(ctx context.Context) ([]*PelicanGroupConfig, error)
	ListEnabledGroupConfigs(ctx context.Context) ([]*PelicanGroupConfig, error)
	UpsertGroupConfig(ctx context.Context, cfg *PelicanGroupConfig) (*PelicanGroupConfig, error)
	TouchGroupLastRun(ctx context.Context, groupID int64, runAt time.Time) error

	CreateResult(ctx context.Context, res *PelicanTestResult) error
	GetResultByID(ctx context.Context, id int64) (*PelicanTestResult, error)
	UpdateResultDisableFlag(ctx context.Context, id int64, disable bool) error
	ListRecentResultsByGroup(ctx context.Context, groupID int64, limit int, since time.Time) ([]*PelicanTestResult, error)
	ListAccountSampleStats(ctx context.Context, groupID int64, since time.Time) (map[int64]PelicanAccountSampleStat, error)
	CleanupRetention(ctx context.Context, maxPerGroup int, retentionDays int) error
}
