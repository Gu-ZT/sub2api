package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

type pelicanBenchmarkRepository struct {
	db *sql.DB
}

// NewPelicanBenchmarkRepository creates a raw-SQL repository for pelican benchmark tables.
func NewPelicanBenchmarkRepository(db *sql.DB) service.PelicanBenchmarkRepository {
	return &pelicanBenchmarkRepository{db: db}
}

func (r *pelicanBenchmarkRepository) GetGroupConfig(ctx context.Context, groupID int64) (*service.PelicanGroupConfig, error) {
	const q = `
		SELECT group_id, enabled, mode, interval_minutes, jitter_percent, sample_count,
		       model_id, reasoning_effort, last_run_at, created_at, updated_at
		FROM pelican_group_configs
		WHERE group_id = $1
	`
	cfg := &service.PelicanGroupConfig{}
	var lastRun sql.NullTime
	err := r.db.QueryRowContext(ctx, q, groupID).Scan(
		&cfg.GroupID,
		&cfg.Enabled,
		&cfg.Mode,
		&cfg.IntervalMinutes,
		&cfg.JitterPercent,
		&cfg.SampleCount,
		&cfg.ModelID,
		&cfg.ReasoningEffort,
		&lastRun,
		&cfg.CreatedAt,
		&cfg.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return &service.PelicanGroupConfig{
			GroupID:         groupID,
			Enabled:         false,
			Mode:            service.PelicanModeSVG,
			IntervalMinutes: service.DefaultPelicanIntervalMinutes,
			JitterPercent:   service.DefaultPelicanJitterPercent,
			SampleCount:     service.DefaultPelicanSampleCount,
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get pelican group config: %w", err)
	}
	cfg.Mode = service.NormalizePelicanMode(cfg.Mode)
	if lastRun.Valid {
		t := lastRun.Time
		cfg.LastRunAt = &t
	}
	return cfg, nil
}

func (r *pelicanBenchmarkRepository) ListGroupConfigs(ctx context.Context) ([]*service.PelicanGroupConfig, error) {
	return r.listGroupConfigsWithFilter(ctx, false)
}

func (r *pelicanBenchmarkRepository) ListEnabledGroupConfigs(ctx context.Context) ([]*service.PelicanGroupConfig, error) {
	return r.listGroupConfigsWithFilter(ctx, true)
}

func (r *pelicanBenchmarkRepository) listGroupConfigsWithFilter(ctx context.Context, onlyEnabled bool) ([]*service.PelicanGroupConfig, error) {
	q := `
		SELECT group_id, enabled, mode, interval_minutes, jitter_percent, sample_count,
		       model_id, reasoning_effort, last_run_at, created_at, updated_at
		FROM pelican_group_configs
	`
	if onlyEnabled {
		q += ` WHERE enabled = TRUE`
	}
	q += ` ORDER BY group_id ASC`

	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list pelican group configs: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []*service.PelicanGroupConfig
	for rows.Next() {
		cfg := &service.PelicanGroupConfig{}
		var lastRun sql.NullTime
		if err := rows.Scan(
			&cfg.GroupID,
			&cfg.Enabled,
			&cfg.Mode,
			&cfg.IntervalMinutes,
			&cfg.JitterPercent,
			&cfg.SampleCount,
			&cfg.ModelID,
			&cfg.ReasoningEffort,
			&lastRun,
			&cfg.CreatedAt,
			&cfg.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan pelican group config: %w", err)
		}
		cfg.Mode = service.NormalizePelicanMode(cfg.Mode)
		if lastRun.Valid {
			t := lastRun.Time
			cfg.LastRunAt = &t
		}
		out = append(out, cfg)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate pelican group configs: %w", err)
	}
	return out, nil
}

func (r *pelicanBenchmarkRepository) UpsertGroupConfig(ctx context.Context, cfg *service.PelicanGroupConfig) (*service.PelicanGroupConfig, error) {
	const q = `
		INSERT INTO pelican_group_configs (
			group_id, enabled, mode, interval_minutes, jitter_percent, sample_count,
			model_id, reasoning_effort, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW(), NOW())
		ON CONFLICT (group_id) DO UPDATE SET
			enabled = EXCLUDED.enabled,
			mode = EXCLUDED.mode,
			interval_minutes = EXCLUDED.interval_minutes,
			jitter_percent = EXCLUDED.jitter_percent,
			sample_count = EXCLUDED.sample_count,
			model_id = EXCLUDED.model_id,
			reasoning_effort = EXCLUDED.reasoning_effort,
			updated_at = NOW()
		RETURNING group_id, enabled, mode, interval_minutes, jitter_percent, sample_count,
		          model_id, reasoning_effort, last_run_at, created_at, updated_at
	`
	out := &service.PelicanGroupConfig{}
	var lastRun sql.NullTime
	err := r.db.QueryRowContext(
		ctx, q,
		cfg.GroupID,
		cfg.Enabled,
		service.NormalizePelicanMode(cfg.Mode),
		cfg.IntervalMinutes,
		cfg.JitterPercent,
		cfg.SampleCount,
		cfg.ModelID,
		cfg.ReasoningEffort,
	).Scan(
		&out.GroupID,
		&out.Enabled,
		&out.Mode,
		&out.IntervalMinutes,
		&out.JitterPercent,
		&out.SampleCount,
		&out.ModelID,
		&out.ReasoningEffort,
		&lastRun,
		&out.CreatedAt,
		&out.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("upsert pelican group config: %w", err)
	}
	out.Mode = service.NormalizePelicanMode(out.Mode)
	if lastRun.Valid {
		t := lastRun.Time
		out.LastRunAt = &t
	}
	return out, nil
}

func (r *pelicanBenchmarkRepository) TouchGroupLastRun(ctx context.Context, groupID int64, runAt time.Time) error {
	const q = `UPDATE pelican_group_configs SET last_run_at = $2, updated_at = NOW() WHERE group_id = $1`
	_, err := r.db.ExecContext(ctx, q, groupID, runAt)
	return err
}

func (r *pelicanBenchmarkRepository) CreateResult(ctx context.Context, res *service.PelicanTestResult) error {
	usageJSON := []byte("{}")
	if res.AccountUsageSnapshot != nil {
		if b, err := json.Marshal(res.AccountUsageSnapshot); err == nil {
			usageJSON = b
		}
	}

	const q = `
		INSERT INTO pelican_test_results (
			group_id, account_id, platform, mode, model_id, reasoning_effort,
			svg_content, raw_output, screenshot_data_url, disable_account, reason, status,
			error_message, duration_ms, input_tokens, output_tokens, total_tokens,
			account_name, account_email, account_usage_snapshot, created_at
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10, $11, $12,
			$13, $14, $15, $16, $17,
			$18, $19, $20, COALESCE($21, NOW())
		)
		RETURNING id, created_at
	`
	var createdAtArg any
	if !res.CreatedAt.IsZero() {
		createdAtArg = res.CreatedAt
	}
	err := r.db.QueryRowContext(
		ctx, q,
		res.GroupID, res.AccountID, res.Platform, service.NormalizePelicanMode(res.Mode), res.ModelID, res.ReasoningEffort,
		res.SVGContent, res.RawOutput, res.ScreenshotDataURL, res.DisableAccount, res.Reason, res.Status,
		res.ErrorMessage, res.DurationMs, res.InputTokens, res.OutputTokens, res.TotalTokens,
		res.AccountName, res.AccountEmail, usageJSON, createdAtArg,
	).Scan(&res.ID, &res.CreatedAt)
	if err != nil {
		return fmt.Errorf("create pelican test result: %w", err)
	}
	return nil
}

func (r *pelicanBenchmarkRepository) GetResultByID(ctx context.Context, id int64) (*service.PelicanTestResult, error) {
	const q = `
		SELECT id, group_id, account_id, platform, mode, model_id, reasoning_effort,
		       svg_content, raw_output, screenshot_data_url, disable_account, reason, status,
		       error_message, duration_ms, input_tokens, output_tokens, total_tokens,
		       account_name, account_email, account_usage_snapshot, created_at
		FROM pelican_test_results
		WHERE id = $1
	`
	item := &service.PelicanTestResult{}
	var usageRaw []byte
	err := r.db.QueryRowContext(ctx, q, id).Scan(
		&item.ID, &item.GroupID, &item.AccountID, &item.Platform, &item.Mode, &item.ModelID, &item.ReasoningEffort,
		&item.SVGContent, &item.RawOutput, &item.ScreenshotDataURL, &item.DisableAccount, &item.Reason, &item.Status,
		&item.ErrorMessage, &item.DurationMs, &item.InputTokens, &item.OutputTokens, &item.TotalTokens,
		&item.AccountName, &item.AccountEmail, &usageRaw, &item.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get pelican result: %w", err)
	}
	item.Mode = service.NormalizePelicanMode(item.Mode)
	if len(usageRaw) > 2 {
		var snap service.PelicanAccountUsageSnapshot
		if err := json.Unmarshal(usageRaw, &snap); err == nil {
			if snap.Window5hUsedPercent != nil || snap.Window7dUsedPercent != nil || snap.PlanType != "" {
				item.AccountUsageSnapshot = &snap
			}
		}
	}
	return item, nil
}

func (r *pelicanBenchmarkRepository) UpdateResultDisableFlag(ctx context.Context, id int64, disable bool) error {
	const q = `UPDATE pelican_test_results SET disable_account = $2 WHERE id = $1`
	_, err := r.db.ExecContext(ctx, q, id, disable)
	return err
}

func (r *pelicanBenchmarkRepository) ListRecentResultsByGroup(
	ctx context.Context,
	groupID int64,
	limit int,
	since time.Time,
) ([]*service.PelicanTestResult, error) {
	if limit <= 0 {
		limit = service.DefaultPelicanRetentionPerGroup
	}
	const q = `
		SELECT id, group_id, account_id, platform, mode, model_id, reasoning_effort,
		       svg_content, raw_output, screenshot_data_url, disable_account, reason, status,
		       error_message, duration_ms, input_tokens, output_tokens, total_tokens,
		       account_name, account_email, account_usage_snapshot, created_at
		FROM pelican_test_results
		WHERE group_id = $1 AND created_at >= $2
		ORDER BY created_at DESC, id DESC
		LIMIT $3
	`
	rows, err := r.db.QueryContext(ctx, q, groupID, since, limit)
	if err != nil {
		return nil, fmt.Errorf("list pelican results: %w", err)
	}
	defer func() { _ = rows.Close() }()

	out := make([]*service.PelicanTestResult, 0)
	for rows.Next() {
		item := &service.PelicanTestResult{}
		var usageRaw []byte
		if err := rows.Scan(
			&item.ID, &item.GroupID, &item.AccountID, &item.Platform, &item.Mode, &item.ModelID, &item.ReasoningEffort,
			&item.SVGContent, &item.RawOutput, &item.ScreenshotDataURL, &item.DisableAccount, &item.Reason, &item.Status,
			&item.ErrorMessage, &item.DurationMs, &item.InputTokens, &item.OutputTokens, &item.TotalTokens,
			&item.AccountName, &item.AccountEmail, &usageRaw, &item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan pelican result: %w", err)
		}
		item.Mode = service.NormalizePelicanMode(item.Mode)
		if len(usageRaw) > 2 {
			var snap service.PelicanAccountUsageSnapshot
			if err := json.Unmarshal(usageRaw, &snap); err == nil {
				if snap.Window5hUsedPercent != nil || snap.Window7dUsedPercent != nil || snap.PlanType != "" {
					item.AccountUsageSnapshot = &snap
				}
			}
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate pelican results: %w", err)
	}
	return out, nil
}

func (r *pelicanBenchmarkRepository) ListAccountSampleStats(
	ctx context.Context,
	groupID int64,
	since time.Time,
) (map[int64]service.PelicanAccountSampleStat, error) {
	const q = `
		SELECT account_id, MAX(created_at) AS last_tested, COUNT(*) AS recent_count
		FROM pelican_test_results
		WHERE group_id = $1 AND created_at >= $2
		GROUP BY account_id
	`
	rows, err := r.db.QueryContext(ctx, q, groupID, since)
	if err != nil {
		return nil, fmt.Errorf("list pelican account sample stats: %w", err)
	}
	defer func() { _ = rows.Close() }()

	stats := make(map[int64]service.PelicanAccountSampleStat)
	for rows.Next() {
		var accountID int64
		var lastTested sql.NullTime
		var count int
		if err := rows.Scan(&accountID, &lastTested, &count); err != nil {
			return nil, fmt.Errorf("scan pelican sample stat: %w", err)
		}
		st := service.PelicanAccountSampleStat{
			AccountID:   accountID,
			RecentCount: count,
		}
		if lastTested.Valid {
			t := lastTested.Time
			st.LastTested = &t
		}
		stats[accountID] = st
	}
	return stats, rows.Err()
}

func (r *pelicanBenchmarkRepository) CleanupRetention(ctx context.Context, maxPerGroup int, retentionDays int) error {
	if retentionDays > 0 {
		cutoff := time.Now().AddDate(0, 0, -retentionDays)
		if _, err := r.db.ExecContext(ctx, `DELETE FROM pelican_test_results WHERE created_at < $1`, cutoff); err != nil {
			return fmt.Errorf("cleanup expired pelican results: %w", err)
		}
	}
	if maxPerGroup > 0 {
		const trimQuery = `
			DELETE FROM pelican_test_results
			WHERE id IN (
				SELECT id FROM (
					SELECT id, ROW_NUMBER() OVER (PARTITION BY group_id ORDER BY created_at DESC, id DESC) AS rn
					FROM pelican_test_results
				) ranked
				WHERE rn > $1
			)
		`
		if _, err := r.db.ExecContext(ctx, trimQuery, maxPerGroup); err != nil {
			return fmt.Errorf("trim excess pelican results per group: %w", err)
		}
	}
	return nil
}
