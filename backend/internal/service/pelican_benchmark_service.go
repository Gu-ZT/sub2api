package service

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// PelicanScheduler is notified when a group's pelican config is updated.
type PelicanScheduler interface {
	Schedule(cfg *PelicanGroupConfig)
	Unschedule(groupID int64)
}

// PelicanBenchmarkService coordinates pelican intelligence benchmarks across groups.
type PelicanBenchmarkService struct {
	repo               PelicanBenchmarkRepository
	settingRepo        SettingRepository
	groupRepo          GroupRepository
	accountRepo        AccountRepository
	accountTestService *AccountTestService
	httpClient         *http.Client
	scheduler          PelicanScheduler
}

// NewPelicanBenchmarkService creates a new PelicanBenchmarkService.
func NewPelicanBenchmarkService(
	repo PelicanBenchmarkRepository,
	settingRepo SettingRepository,
	groupRepo GroupRepository,
	accountRepo AccountRepository,
	accountTestService *AccountTestService,
) *PelicanBenchmarkService {
	return &PelicanBenchmarkService{
		repo:               repo,
		settingRepo:        settingRepo,
		groupRepo:          groupRepo,
		accountRepo:        accountRepo,
		accountTestService: accountTestService,
		httpClient:         &http.Client{Timeout: 90 * time.Second},
	}
}

// SetScheduler attaches the background runner to avoid wire circular dependencies.
func (s *PelicanBenchmarkService) SetScheduler(sched PelicanScheduler) {
	s.scheduler = sched
}

// ==================== Global Judge Config ====================

func (s *PelicanBenchmarkService) getJudgeConfigInternal(ctx context.Context) (*PelicanJudgeConfig, error) {
	keys := []string{
		SettingKeyPelicanJudgeBaseURL,
		SettingKeyPelicanJudgeAPIKey,
		SettingKeyPelicanJudgeModel,
		SettingKeyPelicanJudgeRefImage,
		SettingKeyPelicanTestPrompt,
		SettingKeyPelicanCialloPrompt,
		SettingKeyPelicanCialloMatchRules,
		SettingKeyPelicanJudgePrompt,
		SettingKeyPelicanRetentionPerGroup,
		SettingKeyPelicanRetentionDays,
		SettingKeyPelicanTestContextSize,
		SettingKeyPelicanTestMaxOutputTokens,
		SettingKeyPelicanJudgeContextSize,
		SettingKeyPelicanJudgeMaxOutput,
	}
	values, err := s.settingRepo.GetMultiple(ctx, keys)
	if err != nil {
		return nil, fmt.Errorf("load pelican settings: %w", err)
	}
	retPerGroup := DefaultPelicanRetentionPerGroup
	if v, err := strconv.Atoi(strings.TrimSpace(values[SettingKeyPelicanRetentionPerGroup])); err == nil && v > 0 {
		retPerGroup = v
	}
	retDays := DefaultPelicanRetentionDays
	if v, err := strconv.Atoi(strings.TrimSpace(values[SettingKeyPelicanRetentionDays])); err == nil && v > 0 {
		retDays = v
	}
	testContextSize := DefaultPelicanTestContextSize
	if v, err := strconv.Atoi(strings.TrimSpace(values[SettingKeyPelicanTestContextSize])); err == nil && v > 0 {
		testContextSize = v
	}
	testMaxOutput := DefaultPelicanTestMaxOutputTokens
	if v, err := strconv.Atoi(strings.TrimSpace(values[SettingKeyPelicanTestMaxOutputTokens])); err == nil && v > 0 {
		testMaxOutput = v
	}
	judgeContextSize := DefaultPelicanJudgeContextSize
	if v, err := strconv.Atoi(strings.TrimSpace(values[SettingKeyPelicanJudgeContextSize])); err == nil && v > 0 {
		judgeContextSize = v
	}
	judgeMaxOutput := DefaultPelicanJudgeMaxOutputTokens
	if v, err := strconv.Atoi(strings.TrimSpace(values[SettingKeyPelicanJudgeMaxOutput])); err == nil && v > 0 {
		judgeMaxOutput = v
	}
	apiKey := strings.TrimSpace(values[SettingKeyPelicanJudgeAPIKey])
	testPrompt := strings.TrimSpace(values[SettingKeyPelicanTestPrompt])
	if testPrompt == "" {
		testPrompt = DefaultPelicanPrompt
	}
	cialloPrompt := strings.TrimSpace(values[SettingKeyPelicanCialloPrompt])
	if cialloPrompt == "" {
		cialloPrompt = DefaultPelicanCialloPrompt
	}
	cialloMatchRules := strings.TrimSpace(values[SettingKeyPelicanCialloMatchRules])
	if cialloMatchRules == "" {
		cialloMatchRules = DefaultPelicanCialloMatchRules
	}
	judgePrompt := strings.TrimSpace(values[SettingKeyPelicanJudgePrompt])
	if judgePrompt == "" {
		judgePrompt = DefaultPelicanJudgePrompt
	}
	return &PelicanJudgeConfig{
		BaseURL:              strings.TrimSpace(values[SettingKeyPelicanJudgeBaseURL]),
		APIKey:               apiKey,
		APIKeyConfigured:     apiKey != "",
		Model:                strings.TrimSpace(values[SettingKeyPelicanJudgeModel]),
		ReferenceImage:       strings.TrimSpace(values[SettingKeyPelicanJudgeRefImage]),
		TestPrompt:           testPrompt,
		CialloPrompt:         cialloPrompt,
		CialloMatchRules:     cialloMatchRules,
		JudgePrompt:          judgePrompt,
		RetentionPerGroup:    retPerGroup,
		RetentionDays:        retDays,
		TestContextSize:      testContextSize,
		TestMaxOutputTokens:  testMaxOutput,
		JudgeContextSize:     judgeContextSize,
		JudgeMaxOutputTokens: judgeMaxOutput,
	}, nil
}

// GetJudgeConfig returns the global judge configuration with the API key redacted.
func (s *PelicanBenchmarkService) GetJudgeConfig(ctx context.Context) (*PelicanJudgeConfig, error) {
	cfg, err := s.getJudgeConfigInternal(ctx)
	if err != nil {
		return nil, err
	}
	cfg.APIKey = ""
	return cfg, nil
}

func clampInt(v, minVal, maxVal int) int {
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}

// UpdateJudgeConfig persists updates to the global judge configuration.
func (s *PelicanBenchmarkService) UpdateJudgeConfig(ctx context.Context, req *PelicanJudgeConfigUpdate) (*PelicanJudgeConfig, error) {
	if req == nil {
		return s.GetJudgeConfig(ctx)
	}
	updates := make(map[string]string)
	if req.BaseURL != nil {
		updates[SettingKeyPelicanJudgeBaseURL] = strings.TrimSpace(*req.BaseURL)
	}
	if req.APIKey != nil {
		trimmed := strings.TrimSpace(*req.APIKey)
		if trimmed != "" {
			updates[SettingKeyPelicanJudgeAPIKey] = trimmed
		}
	}
	if req.Model != nil {
		updates[SettingKeyPelicanJudgeModel] = strings.TrimSpace(*req.Model)
	}
	if req.ReferenceImage != nil {
		updates[SettingKeyPelicanJudgeRefImage] = strings.TrimSpace(*req.ReferenceImage)
	}
	if req.TestPrompt != nil {
		updates[SettingKeyPelicanTestPrompt] = strings.TrimSpace(*req.TestPrompt)
	}
	if req.CialloPrompt != nil {
		updates[SettingKeyPelicanCialloPrompt] = strings.TrimSpace(*req.CialloPrompt)
	}
	if req.CialloMatchRules != nil {
		updates[SettingKeyPelicanCialloMatchRules] = strings.TrimSpace(*req.CialloMatchRules)
	}
	if req.JudgePrompt != nil {
		updates[SettingKeyPelicanJudgePrompt] = strings.TrimSpace(*req.JudgePrompt)
	}
	if req.RetentionPerGroup != nil && *req.RetentionPerGroup > 0 {
		updates[SettingKeyPelicanRetentionPerGroup] = strconv.Itoa(clampInt(*req.RetentionPerGroup, 1, 100))
	}
	if req.RetentionDays != nil && *req.RetentionDays > 0 {
		updates[SettingKeyPelicanRetentionDays] = strconv.Itoa(clampInt(*req.RetentionDays, 1, 90))
	}
	if req.TestContextSize != nil && *req.TestContextSize > 0 {
		updates[SettingKeyPelicanTestContextSize] = strconv.Itoa(clampInt(*req.TestContextSize, 1024, 2000000))
	}
	if req.TestMaxOutputTokens != nil && *req.TestMaxOutputTokens > 0 {
		updates[SettingKeyPelicanTestMaxOutputTokens] = strconv.Itoa(clampInt(*req.TestMaxOutputTokens, 256, 131072))
	}
	if req.JudgeContextSize != nil && *req.JudgeContextSize > 0 {
		updates[SettingKeyPelicanJudgeContextSize] = strconv.Itoa(clampInt(*req.JudgeContextSize, 1024, 2000000))
	}
	if req.JudgeMaxOutputTokens != nil && *req.JudgeMaxOutputTokens > 0 {
		updates[SettingKeyPelicanJudgeMaxOutput] = strconv.Itoa(clampInt(*req.JudgeMaxOutputTokens, 128, 65536))
	}
	if len(updates) > 0 {
		if err := s.settingRepo.SetMultiple(ctx, updates); err != nil {
			return nil, fmt.Errorf("save pelican settings: %w", err)
		}
	}
	return s.GetJudgeConfig(ctx)
}

// ==================== Group Config ====================

func (s *PelicanBenchmarkService) GetGroupConfig(ctx context.Context, groupID int64) (*PelicanGroupConfig, error) {
	return s.repo.GetGroupConfig(ctx, groupID)
}

func (s *PelicanBenchmarkService) ListGroupConfigs(ctx context.Context) ([]*PelicanGroupConfig, error) {
	return s.repo.ListGroupConfigs(ctx)
}

func (s *PelicanBenchmarkService) ListEnabledGroupConfigs(ctx context.Context) ([]*PelicanGroupConfig, error) {
	return s.repo.ListEnabledGroupConfigs(ctx)
}

func (s *PelicanBenchmarkService) UpdateGroupConfig(ctx context.Context, cfg *PelicanGroupConfig) (*PelicanGroupConfig, error) {
	if cfg == nil || cfg.GroupID <= 0 {
		return nil, fmt.Errorf("invalid group_id")
	}
	normalized := *cfg
	normalized.Mode = NormalizePelicanMode(normalized.Mode)
	if normalized.IntervalMinutes < 5 {
		normalized.IntervalMinutes = DefaultPelicanIntervalMinutes
	}
	if normalized.JitterPercent < 0 {
		normalized.JitterPercent = 0
	}
	if normalized.JitterPercent > 50 {
		normalized.JitterPercent = 50
	}
	if normalized.SampleCount < 1 {
		normalized.SampleCount = 1
	}
	if normalized.SampleCount > 20 {
		normalized.SampleCount = 20
	}
	normalized.ModelID = strings.TrimSpace(normalized.ModelID)
	normalized.ReasoningEffort = strings.TrimSpace(normalized.ReasoningEffort)

	saved, err := s.repo.UpsertGroupConfig(ctx, &normalized)
	if err != nil {
		return nil, err
	}
	if s.scheduler != nil {
		if saved.Enabled {
			s.scheduler.Schedule(saved)
		} else {
			s.scheduler.Unschedule(saved.GroupID)
		}
	}
	return saved, nil
}

// ==================== Weighted Decay Random Sampling ====================

// SelectWeightedAccounts selects up to count accounts without replacement,
// giving lower weight to accounts that have already been tested recently.
func SelectWeightedAccounts(
	candidates []*Account,
	stats map[int64]PelicanAccountSampleStat,
	count int,
	now time.Time,
	rng *rand.Rand,
) []*Account {
	if count <= 0 || len(candidates) == 0 {
		return nil
	}
	if count >= len(candidates) {
		out := make([]*Account, len(candidates))
		copy(out, candidates)
		return out
	}

	type weightedItem struct {
		account *Account
		weight  float64
	}
	pool := make([]weightedItem, 0, len(candidates))
	for _, acc := range candidates {
		w := 1.0
		if st, ok := stats[acc.ID]; ok && st.RecentCount > 0 {
			// Frequency decay: each recent test halves/reduces weight sharply.
			freqFactor := 1.0 / (1.0 + float64(st.RecentCount)*2.5)
			// Recency decay: accounts tested in the last few hours get extra penalty.
			recencyFactor := 1.0
			if st.LastTested != nil {
				hoursSince := now.Sub(*st.LastTested).Hours()
				if hoursSince < 0 {
					hoursSince = 0
				}
				// Approaches 1.0 over 48 hours; very small immediately after testing.
				recencyFactor = 0.1 + 0.9*(1.0-math.Exp(-hoursSince/24.0))
			}
			w = math.Max(0.02, freqFactor*recencyFactor)
		}
		pool = append(pool, weightedItem{account: acc, weight: w})
	}

	randFloat := func() float64 {
		if rng != nil {
			return rng.Float64()
		}
		return rand.Float64()
	}

	selected := make([]*Account, 0, count)
	for len(selected) < count && len(pool) > 0 {
		totalWeight := 0.0
		for _, item := range pool {
			totalWeight += item.weight
		}
		pick := randFloat() * totalWeight
		chosenIdx := len(pool) - 1
		accWeight := 0.0
		for i, item := range pool {
			accWeight += item.weight
			if pick <= accWeight {
				chosenIdx = i
				break
			}
		}
		selected = append(selected, pool[chosenIdx].account)
		pool[chosenIdx] = pool[len(pool)-1]
		pool = pool[:len(pool)-1]
	}
	return selected
}

// isPelicanEligibleAccount returns true only when an account is in normal healthy state:
// active, schedulable, not expired, not rate-limited (global or model-level),
// not overloaded, not temporarily unschedulable, and not quota-exceeded.
func isPelicanEligibleAccount(ctx context.Context, acc *Account, modelID string, now time.Time) bool {
	if acc == nil || acc.Status != StatusActive || !acc.Schedulable {
		return false
	}
	if acc.ExpiresAt != nil && !now.Before(*acc.ExpiresAt) {
		return false
	}
	if !acc.IsSchedulableForModelWithContext(ctx, modelID) {
		return false
	}
	if snap := extractAccountUsageSnapshot(acc); snap != nil {
		if isPelicanUsageWindowExhausted(snap.Window5hUsedPercent, snap.Window5hResetAt, now) {
			return false
		}
		if isPelicanUsageWindowExhausted(snap.Window7dUsedPercent, snap.Window7dResetAt, now) {
			return false
		}
	}
	return true
}

func isPelicanUsageWindowExhausted(usedPercent *float64, resetAtStr string, now time.Time) bool {
	if usedPercent == nil || *usedPercent < 100 {
		return false
	}
	resetAtStr = strings.TrimSpace(resetAtStr)
	if resetAtStr == "" {
		return true
	}
	if resetAt, err := time.Parse(time.RFC3339, resetAtStr); err == nil {
		return now.Before(resetAt)
	}
	return true
}

// ==================== Benchmark Execution ====================

// RunGroupBenchmark runs one pelican benchmark round for a group.
func (s *PelicanBenchmarkService) RunGroupBenchmark(ctx context.Context, groupID int64) ([]*PelicanTestResult, error) {
	cfg, err := s.repo.GetGroupConfig(ctx, groupID)
	if err != nil {
		return nil, err
	}
	judgeCfg, err := s.getJudgeConfigInternal(ctx)
	if err != nil {
		return nil, err
	}

	accounts, err := s.accountRepo.ListByGroup(ctx, groupID)
	if err != nil {
		return nil, fmt.Errorf("list group accounts: %w", err)
	}

	now := time.Now()
	eligible := make([]*Account, 0, len(accounts))
	for i := range accounts {
		acc := accounts[i]
		if isPelicanEligibleAccount(ctx, &acc, cfg.ModelID, now) {
			a := acc
			eligible = append(eligible, &a)
		}
	}
	if len(eligible) == 0 {
		return nil, nil
	}

	stats, err := s.repo.ListAccountSampleStats(ctx, groupID, time.Now().AddDate(0, 0, -judgeCfg.RetentionDays))
	if err != nil {
		slog.Warn("pelican: failed to load sample stats, falling back to uniform weights", "group_id", groupID, "error", err)
		stats = map[int64]PelicanAccountSampleStat{}
	}

	picked := SelectWeightedAccounts(eligible, stats, cfg.SampleCount, time.Now(), nil)
	results := make([]*PelicanTestResult, 0, len(picked))

	for _, acc := range picked {
		res := s.runSingleAccount(ctx, cfg, judgeCfg, acc)
		if err := s.repo.CreateResult(ctx, res); err != nil {
			slog.Warn("pelican: failed to persist result", "group_id", groupID, "account_id", acc.ID, "error", err)
		}
		results = append(results, res)
	}

	_ = s.repo.TouchGroupLastRun(ctx, groupID, time.Now())
	_ = s.repo.CleanupRetention(ctx, judgeCfg.RetentionPerGroup, judgeCfg.RetentionDays)
	return results, nil
}

func (s *PelicanBenchmarkService) runSingleAccount(
	ctx context.Context,
	cfg *PelicanGroupConfig,
	judgeCfg *PelicanJudgeConfig,
	acc *Account,
) *PelicanTestResult {
	start := time.Now()
	mode := NormalizePelicanMode(cfg.Mode)
	result := &PelicanTestResult{
		GroupID:              cfg.GroupID,
		AccountID:            acc.ID,
		Platform:             acc.Platform,
		Mode:                 mode,
		ModelID:              cfg.ModelID,
		ReasoningEffort:      cfg.ReasoningEffort,
		Status:               "success",
		AccountName:          acc.Name,
		AccountEmail:         extractAccountEmail(acc),
		AccountUsageSnapshot: extractAccountUsageSnapshot(acc),
		CreatedAt:            start,
	}

	prompt := DefaultPelicanPrompt
	if mode == PelicanModeCiallo {
		prompt = DefaultPelicanCialloPrompt
	}
	testMaxOutput := DefaultPelicanTestMaxOutputTokens
	testContextSize := DefaultPelicanTestContextSize
	if judgeCfg != nil {
		if mode == PelicanModeCiallo {
			if strings.TrimSpace(judgeCfg.CialloPrompt) != "" {
				prompt = strings.TrimSpace(judgeCfg.CialloPrompt)
			}
		} else if strings.TrimSpace(judgeCfg.TestPrompt) != "" {
			prompt = strings.TrimSpace(judgeCfg.TestPrompt)
		}
		if judgeCfg.TestMaxOutputTokens > 0 {
			testMaxOutput = judgeCfg.TestMaxOutputTokens
		}
		if judgeCfg.TestContextSize > 0 {
			testContextSize = judgeCfg.TestContextSize
		}
	}
	if maxPromptChars := testContextSize * 2; maxPromptChars > 0 && len(prompt) > maxPromptChars {
		prompt = prompt[:maxPromptChars]
	}

	testOpts := AccountTestOptions{
		MaxOutputTokens: testMaxOutput,
		ReasoningEffort: cfg.ReasoningEffort,
	}
	rawText, resolvedModel, inputTok, outputTok, testErr := s.invokeAccountForSVG(ctx, acc.ID, cfg.ModelID, prompt, testOpts)
	result.DurationMs = int(time.Since(start).Milliseconds())
	result.RawOutput = rawText
	if resolvedModel != "" {
		result.ModelID = resolvedModel
	}
	if inputTok == 0 {
		inputTok = len([]rune(prompt)) * 2
	}
	if outputTok == 0 && len(rawText) > 0 {
		outputTok = len(rawText) / 4
	}
	result.InputTokens = inputTok
	result.OutputTokens = outputTok
	result.TotalTokens = inputTok + outputTok

	// Refresh latest account usage snapshot after invocation (in case OAuth headers updated it).
	if freshAcc, err := s.accountRepo.GetByID(ctx, acc.ID); err == nil && freshAcc != nil {
		if email := extractAccountEmail(freshAcc); email != "" {
			result.AccountEmail = email
		}
		if snap := extractAccountUsageSnapshot(freshAcc); snap != nil {
			result.AccountUsageSnapshot = snap
		}
	}

	if testErr != nil {
		result.Status = "error"
		result.ErrorMessage = testErr.Error()
		result.Reason = "调用待测账号失败：" + testErr.Error()
		return result
	}

	// Ciallo mode: direct substring match against configured CialloMatchRules, no judge model needed.
	if mode == PelicanModeCiallo {
		matchRules := DefaultPelicanCialloMatchRules
		if judgeCfg != nil && strings.TrimSpace(judgeCfg.CialloMatchRules) != "" {
			matchRules = judgeCfg.CialloMatchRules
		}
		disable, reason := EvaluateCialloOutput(rawText, matchRules)
		result.DisableAccount = disable
		result.Reason = reason
		if disable {
			s.disableAccountForPelican(ctx, acc, reason)
		}
		return result
	}

	svg := ExtractSVG(rawText)
	result.SVGContent = svg
	if svg == "" {
		// Never invoke the judge model without a candidate SVG/screenshot, otherwise the
		// reference image alone would be mistaken for the candidate output.
		preview := strings.TrimSpace(rawText)
		if len(preview) > 200 {
			preview = preview[:200] + "..."
		}
		if preview != "" {
			result.Reason = "待测模型未输出有效 SVG 内容（原始输出预览：" + preview + "）"
		} else {
			result.Reason = "待测模型未输出有效 SVG 内容（输出为空）"
		}
		return result
	}

	if pngDataURL, err := RenderSVGToPNGDataURL(svg, 800, 600); err == nil {
		result.ScreenshotDataURL = pngDataURL
	} else {
		slog.Warn("pelican: svg rasterization failed", "account_id", acc.ID, "error", err)
	}

	// Evaluate with judge model if configured.
	if judgeCfg != nil && judgeCfg.BaseURL != "" && judgeCfg.APIKey != "" && judgeCfg.Model != "" {
		verdict, err := EvaluatePelicanWithJudge(ctx, s.httpClient, judgeCfg, result.ScreenshotDataURL, svg)
		if err != nil {
			result.ErrorMessage = "裁判评估失败: " + err.Error()
			result.Reason = result.ErrorMessage
		} else if verdict != nil {
			result.DisableAccount = verdict.Disable
			result.Reason = verdict.Reason
			if verdict.Disable {
				s.disableAccountForPelican(ctx, acc, verdict.Reason)
			}
		}
	} else {
		result.Reason = "已生成 SVG（未配置全局裁判模型，跳过自动判定）"
	}

	return result
}

func (s *PelicanBenchmarkService) invokeAccountForSVG(
	ctx context.Context,
	accountID int64,
	modelID string,
	prompt string,
	opts AccountTestOptions,
) (text string, resolvedModel string, inputTokens int, outputTokens int, err error) {
	if s.accountTestService == nil {
		return "", modelID, 0, 0, fmt.Errorf("account test service unavailable")
	}
	rec := httptest.NewRecorder()
	ginCtx, _ := gin.CreateTestContext(rec)
	req := httptest.NewRequest(http.MethodPost, "/internal/pelican-test", nil).WithContext(ctx)
	ginCtx.Request = req

	if callErr := s.accountTestService.TestAccountConnection(ginCtx, accountID, modelID, prompt, "", opts); callErr != nil {
		return "", modelID, 0, 0, callErr
	}

	var sb strings.Builder
	var lastErr string
	scanner := bufio.NewScanner(rec.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if payload == "" || payload == "[DONE]" {
			continue
		}
		var ev TestEvent
		if json.Unmarshal([]byte(payload), &ev) != nil {
			continue
		}
		switch ev.Type {
		case "test_start":
			if ev.Model != "" {
				resolvedModel = ev.Model
			}
		case "content":
			sb.WriteString(ev.Text)
		case "error":
			if ev.Error != "" {
				lastErr = ev.Error
			}
		case "test_complete":
			if !ev.Success && ev.Error != "" {
				lastErr = ev.Error
			}
		}
	}

	if lastErr != "" && sb.Len() == 0 {
		return "", resolvedModel, 0, 0, fmt.Errorf("%s", lastErr)
	}
	return sb.String(), resolvedModel, inputTokens, outputTokens, nil
}

// parseCialloMatchRules parses multi-line match rules into OR-ed clauses of AND-ed substrings.
// Each non-empty line is an independent OR condition; within a line, semicolons (';' or '；')
// separate multiple substrings that must all be contained in rawText for that line to match.
func parseCialloMatchRules(rules string) [][]string {
	normalized := strings.ReplaceAll(rules, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")
	clauses := make([][]string, 0, len(lines))
	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		parts := strings.FieldsFunc(line, func(r rune) bool {
			return r == ';' || r == '；'
		})
		terms := make([]string, 0, len(parts))
		for _, p := range parts {
			if term := strings.TrimSpace(p); term != "" {
				terms = append(terms, term)
			}
		}
		if len(terms) > 0 {
			clauses = append(clauses, terms)
		}
	}
	return clauses
}

// EvaluateCialloOutput checks whether rawText satisfies any line in rules.
// If rules yields no valid clauses, DefaultPelicanCialloMatchRules is used.
func EvaluateCialloOutput(rawText string, rules string) (disable bool, reason string) {
	clauses := parseCialloMatchRules(rules)
	if len(clauses) == 0 {
		clauses = parseCialloMatchRules(DefaultPelicanCialloMatchRules)
	}
	for _, terms := range clauses {
		matchedAll := true
		for _, term := range terms {
			if !strings.Contains(rawText, term) {
				matchedAll = false
				break
			}
		}
		if matchedAll {
			return false, PelicanCialloPassReason
		}
	}
	return true, PelicanCialloFailReason
}

func (s *PelicanBenchmarkService) disableAccountForPelican(ctx context.Context, acc *Account, reason string) {
	fresh, err := s.accountRepo.GetByID(ctx, acc.ID)
	if err != nil || fresh == nil {
		return
	}
	fresh.Status = StatusDisabled
	fresh.Schedulable = false
	fresh.ErrorMessage = fmt.Sprintf("[鹈鹕测智自动禁用] %s", strings.TrimSpace(reason))
	if err := s.accountRepo.Update(ctx, fresh); err != nil {
		slog.Warn("pelican: failed to disable account", "account_id", acc.ID, "error", err)
	}
}

// SetResultAccountStatus allows an admin to manually disable or restore the account
// associated with a Pelican benchmark result directly from the showcase detail modal.
func (s *PelicanBenchmarkService) SetResultAccountStatus(ctx context.Context, resultID int64, disable bool) (int64, string, error) {
	res, err := s.repo.GetResultByID(ctx, resultID)
	if err != nil {
		return 0, "", err
	}
	if res == nil {
		return 0, "", fmt.Errorf("pelican result not found")
	}
	if res.AccountID <= 0 {
		return 0, "", fmt.Errorf("result has no associated account")
	}
	acc, err := s.accountRepo.GetByID(ctx, res.AccountID)
	if err != nil {
		return 0, "", err
	}
	if acc == nil {
		return 0, "", fmt.Errorf("account not found")
	}

	if disable {
		acc.Status = StatusDisabled
		acc.Schedulable = false
		reason := strings.TrimSpace(res.Reason)
		if reason == "" {
			reason = "管理员手动标记降智禁用"
		}
		acc.ErrorMessage = fmt.Sprintf("[鹈鹕测智自动禁用] %s", reason)
	} else {
		acc.Status = StatusActive
		acc.Schedulable = true
		acc.ErrorMessage = ""
	}
	if err := s.accountRepo.Update(ctx, acc); err != nil {
		return 0, "", fmt.Errorf("update account status: %w", err)
	}
	_ = s.repo.UpdateResultDisableFlag(ctx, resultID, disable)
	return acc.ID, acc.Status, nil
}

// ==================== Showcase Query ====================

// GetShowcase returns pelican results grouped by group for the frontend showcase page.
// Non-admin callers have sensitive account email, token, and OAuth usage fields stripped.
func (s *PelicanBenchmarkService) GetShowcase(ctx context.Context, isAdmin bool) (*PelicanShowcaseResponse, error) {
	judgeCfg, err := s.getJudgeConfigInternal(ctx)
	if err != nil {
		return nil, err
	}
	configs, err := s.repo.ListGroupConfigs(ctx)
	if err != nil {
		return nil, err
	}

	since := time.Now().AddDate(0, 0, -judgeCfg.RetentionDays)
	groupsOut := make([]*PelicanShowcaseGroup, 0, len(configs))
	accountStatusCache := make(map[int64]string)

	for _, cfg := range configs {
		g, err := s.groupRepo.GetByID(ctx, cfg.GroupID)
		if err != nil || g == nil {
			continue
		}
		items, err := s.repo.ListRecentResultsByGroup(ctx, cfg.GroupID, judgeCfg.RetentionPerGroup, since)
		if err != nil {
			continue
		}
		if !cfg.Enabled && len(items) == 0 {
			continue
		}
		if !isAdmin {
			for _, item := range items {
				item.AccountID = 0
				item.AccountName = ""
				item.AccountEmail = ""
				item.AccountStatus = ""
				item.InputTokens = 0
				item.OutputTokens = 0
				item.TotalTokens = 0
				item.AccountUsageSnapshot = nil
			}
		} else {
			for _, item := range items {
				if item.AccountID <= 0 {
					continue
				}
				if status, ok := accountStatusCache[item.AccountID]; ok {
					item.AccountStatus = status
					continue
				}
				if acc, err := s.accountRepo.GetByID(ctx, item.AccountID); err == nil && acc != nil {
					accountStatusCache[item.AccountID] = acc.Status
					item.AccountStatus = acc.Status
				}
			}
		}
		var lastUpdated *time.Time
		if len(items) > 0 {
			t := items[0].CreatedAt
			lastUpdated = &t
		}
		if items == nil {
			items = make([]*PelicanTestResult, 0)
		}
		groupsOut = append(groupsOut, &PelicanShowcaseGroup{
			GroupID:       g.ID,
			GroupName:     g.Name,
			Platform:      g.Platform,
			Mode:          NormalizePelicanMode(cfg.Mode),
			Enabled:       cfg.Enabled,
			ItemCount:     len(items),
			LastUpdatedAt: lastUpdated,
			Items:         items,
		})
	}

	return &PelicanShowcaseResponse{
		RetentionPerGroup: judgeCfg.RetentionPerGroup,
		RetentionDays:     judgeCfg.RetentionDays,
		IsAdmin:           isAdmin,
		Groups:            groupsOut,
	}, nil
}

// ==================== Account Metadata Helpers ====================

func extractAccountEmail(acc *Account) string {
	if acc == nil {
		return ""
	}
	if acc.Credentials != nil {
		if v, ok := acc.Credentials["email"].(string); ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	if acc.Extra != nil {
		if v, ok := acc.Extra["email"].(string); ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func extractAccountUsageSnapshot(acc *Account) *PelicanAccountUsageSnapshot {
	if acc == nil || acc.Extra == nil {
		return nil
	}
	snap := &PelicanAccountUsageSnapshot{}
	hasAny := false

	if v, ok := asFloat64Ptr(acc.Extra["codex_5h_used_percent"]); ok {
		snap.Window5hUsedPercent = v
		hasAny = true
	}
	if v, ok := acc.Extra["codex_5h_reset_at"].(string); ok && v != "" {
		snap.Window5hResetAt = v
		hasAny = true
	}
	if v, ok := asFloat64Ptr(acc.Extra["codex_7d_used_percent"]); ok {
		snap.Window7dUsedPercent = v
		hasAny = true
	}
	if v, ok := acc.Extra["codex_7d_reset_at"].(string); ok && v != "" {
		snap.Window7dResetAt = v
		hasAny = true
	}
	if v, ok := acc.Extra["plan_type"].(string); ok && v != "" {
		snap.PlanType = v
		hasAny = true
	}
	if !hasAny {
		return nil
	}
	return snap
}

func asFloat64Ptr(v any) (*float64, bool) {
	switch n := v.(type) {
	case float64:
		val := n
		return &val, true
	case int:
		val := float64(n)
		return &val, true
	case int64:
		val := float64(n)
		return &val, true
	case json.Number:
		if f, err := n.Float64(); err == nil {
			return &f, true
		}
	}
	return nil, false
}
