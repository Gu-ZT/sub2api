package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

type activityRepository struct {
	sql sqlExecutor
}

// NewActivityRepository 创建活动仓储实例。
func NewActivityRepository(sqlDB *sql.DB) service.ActivityRepository {
	return &activityRepository{sql: sqlDB}
}

func (r *activityRepository) Create(ctx context.Context, activity *service.Activity) error {
	cfgBytes, err := json.Marshal(activity.Config)
	if err != nil {
		return fmt.Errorf("marshal activity config: %w", err)
	}
	now := time.Now().UTC()
	rows, err := r.sql.QueryContext(ctx, `
		INSERT INTO activities (
			name, description, type, status, group_ids,
			starts_at, ends_at, config, created_by, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8::jsonb, $9, $10, $10)
		RETURNING id, created_at, updated_at
	`,
		activity.Name,
		activity.Description,
		activity.Type,
		activity.Status,
		pq.Array(activity.GroupIDs),
		activity.StartsAt.UTC(),
		activity.EndsAt.UTC(),
		string(cfgBytes),
		activity.CreatedBy,
		now,
	)
	if err != nil {
		return fmt.Errorf("create activity: %w", err)
	}
	defer func() { _ = rows.Close() }()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return fmt.Errorf("create activity: %w", err)
		}
		return errors.New("create activity: no row returned")
	}
	if err := rows.Scan(&activity.ID, &activity.CreatedAt, &activity.UpdatedAt); err != nil {
		return fmt.Errorf("scan created activity: %w", err)
	}
	return rows.Err()
}

func (r *activityRepository) Update(ctx context.Context, activity *service.Activity) error {
	cfgBytes, err := json.Marshal(activity.Config)
	if err != nil {
		return fmt.Errorf("marshal activity config: %w", err)
	}
	res, err := r.sql.ExecContext(ctx, `
		UPDATE activities
		SET name = $1,
			description = $2,
			type = $3,
			status = $4,
			group_ids = $5,
			starts_at = $6,
			ends_at = $7,
			config = $8::jsonb,
			updated_at = NOW()
		WHERE id = $9
	`,
		activity.Name,
		activity.Description,
		activity.Type,
		activity.Status,
		pq.Array(activity.GroupIDs),
		activity.StartsAt.UTC(),
		activity.EndsAt.UTC(),
		string(cfgBytes),
		activity.ID,
	)
	if err != nil {
		return fmt.Errorf("update activity: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update activity rows affected: %w", err)
	}
	if affected == 0 {
		return service.ErrActivityNotFound
	}
	return nil
}

func (r *activityRepository) Delete(ctx context.Context, id int64) error {
	res, err := r.sql.ExecContext(ctx, `DELETE FROM activities WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete activity: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete activity rows affected: %w", err)
	}
	if affected == 0 {
		return service.ErrActivityNotFound
	}
	return nil
}

const activitySelectColumns = `
	id, name, description, type, status, group_ids,
	starts_at, ends_at, config, settled_at, settlement_summary,
	created_by, created_at, updated_at
`

func scanActivityRow(rows *sql.Rows) (*service.Activity, error) {
	var act service.Activity
	var groupIDs pq.Int64Array
	var cfgRaw []byte
	var settledAt sql.NullTime
	var summaryRaw []byte
	var createdBy sql.NullInt64

	if err := rows.Scan(
		&act.ID,
		&act.Name,
		&act.Description,
		&act.Type,
		&act.Status,
		&groupIDs,
		&act.StartsAt,
		&act.EndsAt,
		&cfgRaw,
		&settledAt,
		&summaryRaw,
		&createdBy,
		&act.CreatedAt,
		&act.UpdatedAt,
	); err != nil {
		return nil, fmt.Errorf("scan activity: %w", err)
	}

	act.GroupIDs = make([]int64, len(groupIDs))
	copy(act.GroupIDs, groupIDs)
	if len(cfgRaw) > 0 {
		if err := json.Unmarshal(cfgRaw, &act.Config); err != nil {
			return nil, fmt.Errorf("unmarshal activity config (id=%d): %w", act.ID, err)
		}
	}
	if settledAt.Valid {
		t := settledAt.Time
		act.SettledAt = &t
	}
	if len(summaryRaw) > 0 && string(summaryRaw) != "null" {
		var summary service.ActivitySettlementSummary
		if err := json.Unmarshal(summaryRaw, &summary); err == nil {
			act.SettlementSummary = &summary
		}
	}
	if createdBy.Valid {
		v := createdBy.Int64
		act.CreatedBy = &v
	}
	return &act, nil
}

func (r *activityRepository) GetByID(ctx context.Context, id int64) (*service.Activity, error) {
	rows, err := r.sql.QueryContext(ctx, `SELECT `+activitySelectColumns+` FROM activities WHERE id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("get activity: %w", err)
	}
	defer func() { _ = rows.Close() }()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("get activity: %w", err)
		}
		return nil, service.ErrActivityNotFound
	}
	act, err := scanActivityRow(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return act, nil
}

func (r *activityRepository) List(ctx context.Context, filter service.ActivityListFilter) ([]service.Activity, error) {
	clauses := make([]string, 0, 2)
	args := make([]any, 0, 2)
	if t := strings.TrimSpace(filter.Type); t != "" {
		args = append(args, t)
		clauses = append(clauses, fmt.Sprintf("type = $%d", len(args)))
	}
	if s := strings.TrimSpace(filter.Status); s != "" {
		args = append(args, s)
		clauses = append(clauses, fmt.Sprintf("status = $%d", len(args)))
	}
	query := `SELECT ` + activitySelectColumns + ` FROM activities`
	if len(clauses) > 0 {
		query += ` WHERE ` + strings.Join(clauses, " AND ")
	}
	query += ` ORDER BY created_at DESC, id DESC`

	rows, err := r.sql.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list activities: %w", err)
	}
	defer func() { _ = rows.Close() }()

	out := make([]service.Activity, 0)
	for rows.Next() {
		act, err := scanActivityRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *act)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate activities: %w", err)
	}
	return out, nil
}

func (r *activityRepository) ListVisibleCandidates(ctx context.Context) ([]service.Activity, error) {
	rows, err := r.sql.QueryContext(ctx, `
		SELECT `+activitySelectColumns+`
		FROM activities
		WHERE status <> $1
		ORDER BY starts_at DESC, id DESC
	`, service.ActivityStatusDisabled)
	if err != nil {
		return nil, fmt.Errorf("list visible activities: %w", err)
	}
	defer func() { _ = rows.Close() }()

	out := make([]service.Activity, 0)
	for rows.Next() {
		act, err := scanActivityRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *act)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate visible activities: %w", err)
	}
	return out, nil
}

func (r *activityRepository) ListDueUnsettled(ctx context.Context, now time.Time) ([]service.Activity, error) {
	rows, err := r.sql.QueryContext(ctx, `
		SELECT `+activitySelectColumns+`
		FROM activities
		WHERE status = $1 AND ends_at <= $2
		ORDER BY ends_at ASC, id ASC
	`, service.ActivityStatusActive, now.UTC())
	if err != nil {
		return nil, fmt.Errorf("list due activities: %w", err)
	}
	defer func() { _ = rows.Close() }()

	out := make([]service.Activity, 0)
	for rows.Next() {
		act, err := scanActivityRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *act)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate due activities: %w", err)
	}
	return out, nil
}

func (r *activityRepository) ClaimForSettlement(ctx context.Context, id int64) (bool, error) {
	res, err := r.sql.ExecContext(ctx, `
		UPDATE activities
		SET status = $1, updated_at = NOW()
		WHERE id = $2 AND status = $3
	`, service.ActivityStatusSettling, id, service.ActivityStatusActive)
	if err != nil {
		return false, fmt.Errorf("claim activity for settlement: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("claim activity rows affected: %w", err)
	}
	return affected == 1, nil
}

func (r *activityRepository) MarkSettled(ctx context.Context, id int64, settledAt time.Time, summary *service.ActivitySettlementSummary) error {
	var summaryJSON any
	if summary != nil {
		raw, err := json.Marshal(summary)
		if err != nil {
			return fmt.Errorf("marshal settlement summary: %w", err)
		}
		summaryJSON = string(raw)
	}
	_, err := r.sql.ExecContext(ctx, `
		UPDATE activities
		SET status = $1, settled_at = $2, settlement_summary = $3::jsonb, updated_at = NOW()
		WHERE id = $4
	`, service.ActivityStatusSettled, settledAt.UTC(), summaryJSON, id)
	if err != nil {
		return fmt.Errorf("mark activity settled: %w", err)
	}
	return nil
}

func (r *activityRepository) RevertSettlingToActive(ctx context.Context, id int64) error {
	_, err := r.sql.ExecContext(ctx, `
		UPDATE activities
		SET status = $1, updated_at = NOW()
		WHERE id = $2 AND status = $3
	`, service.ActivityStatusActive, id, service.ActivityStatusSettling)
	if err != nil {
		return fmt.Errorf("revert activity settling status: %w", err)
	}
	return nil
}

func (r *activityRepository) ListActiveUsersUsageByGroups(ctx context.Context, groupIDs []int64, startsAt, endsAt time.Time) ([]service.ActivityActiveUser, error) {
	if len(groupIDs) == 0 {
		return nil, nil
	}
	rows, err := r.sql.QueryContext(ctx, `
		SELECT u.id, COALESCE(u.username, ''), COALESCE(ua.url, ''), SUM(ul.actual_cost) AS usage_cost
		FROM usage_logs ul
		INNER JOIN users u ON u.id = ul.user_id AND u.deleted_at IS NULL
		LEFT JOIN user_avatars ua ON ua.user_id = u.id
		WHERE ul.group_id = ANY($1)
			AND ul.created_at >= $2
			AND ul.created_at < $3
			AND ul.actual_cost > 0
		GROUP BY u.id, u.username, ua.url
		HAVING SUM(ul.actual_cost) > 0
		ORDER BY usage_cost DESC, u.id ASC
	`, pq.Array(groupIDs), startsAt.UTC(), endsAt.UTC())
	if err != nil {
		return nil, fmt.Errorf("list active users usage: %w", err)
	}
	defer func() { _ = rows.Close() }()

	out := make([]service.ActivityActiveUser, 0)
	for rows.Next() {
		var u service.ActivityActiveUser
		if err := rows.Scan(&u.UserID, &u.Username, &u.AvatarURL, &u.UsageCost); err != nil {
			return nil, fmt.Errorf("scan active user usage: %w", err)
		}
		out = append(out, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate active user usage: %w", err)
	}
	return out, nil
}

func (r *activityRepository) InsertRewardsIgnoreConflict(ctx context.Context, rewards []service.ActivityReward) error {
	for _, rw := range rewards {
		_, err := r.sql.ExecContext(ctx, `
			INSERT INTO activity_rewards (
				activity_id, user_id, rank, tier_name, amount, usage_cost, status, error_message
			) VALUES ($1, $2, $3, $4, $5, $6, $7, '')
			ON CONFLICT (activity_id, user_id) DO NOTHING
		`, rw.ActivityID, rw.UserID, rw.Rank, rw.TierName, rw.Amount, rw.UsageCost, service.ActivityRewardStatusPending)
		if err != nil {
			return fmt.Errorf("insert activity reward (activity_id=%d user_id=%d): %w", rw.ActivityID, rw.UserID, err)
		}
	}
	return nil
}

func (r *activityRepository) ListRewardsByActivityID(ctx context.Context, activityID int64) ([]service.ActivityReward, error) {
	rows, err := r.sql.QueryContext(ctx, `
		SELECT
			ar.id, ar.activity_id, ar.user_id,
			COALESCE(u.username, ''), COALESCE(ua.url, ''),
			ar.rank, ar.tier_name, ar.amount, ar.usage_cost,
			ar.status, ar.error_message, ar.paid_at, ar.created_at
		FROM activity_rewards ar
		LEFT JOIN users u ON u.id = ar.user_id
		LEFT JOIN user_avatars ua ON ua.user_id = ar.user_id
		WHERE ar.activity_id = $1
		ORDER BY ar.rank ASC, ar.amount DESC, ar.id ASC
	`, activityID)
	if err != nil {
		return nil, fmt.Errorf("list activity rewards: %w", err)
	}
	defer func() { _ = rows.Close() }()

	out := make([]service.ActivityReward, 0)
	for rows.Next() {
		var rw service.ActivityReward
		var paidAt sql.NullTime
		if err := rows.Scan(
			&rw.ID,
			&rw.ActivityID,
			&rw.UserID,
			&rw.Username,
			&rw.AvatarURL,
			&rw.Rank,
			&rw.TierName,
			&rw.Amount,
			&rw.UsageCost,
			&rw.Status,
			&rw.ErrorMessage,
			&paidAt,
			&rw.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan activity reward: %w", err)
		}
		if paidAt.Valid {
			t := paidAt.Time
			rw.PaidAt = &t
		}
		out = append(out, rw)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate activity rewards: %w", err)
	}
	return out, nil
}

func (r *activityRepository) MarkRewardPaid(ctx context.Context, rewardID int64, paidAt time.Time) error {
	_, err := r.sql.ExecContext(ctx, `
		UPDATE activity_rewards
		SET status = $1, error_message = '', paid_at = $2
		WHERE id = $3
	`, service.ActivityRewardStatusPaid, paidAt.UTC(), rewardID)
	if err != nil {
		return fmt.Errorf("mark activity reward paid: %w", err)
	}
	return nil
}

func (r *activityRepository) MarkRewardFailed(ctx context.Context, rewardID int64, errMsg string) error {
	_, err := r.sql.ExecContext(ctx, `
		UPDATE activity_rewards
		SET status = $1, error_message = $2
		WHERE id = $3
	`, service.ActivityRewardStatusFailed, errMsg, rewardID)
	if err != nil {
		return fmt.Errorf("mark activity reward failed: %w", err)
	}
	return nil
}

func (r *activityRepository) ListActiveFlashDiscountRules(ctx context.Context, now time.Time) ([]service.ActiveGroupDiscountRule, error) {
	rows, err := r.sql.QueryContext(ctx, `
		SELECT id, starts_at, ends_at, config
		FROM activities
		WHERE type = $1 AND status = $2 AND ends_at > $3
		ORDER BY id ASC
	`, service.ActivityTypeFlashDiscount, service.ActivityStatusActive, now.UTC())
	if err != nil {
		return nil, fmt.Errorf("list active flash discount rules: %w", err)
	}
	defer func() { _ = rows.Close() }()

	rules := make([]service.ActiveGroupDiscountRule, 0)
	for rows.Next() {
		var actID int64
		var startsAt, endsAt time.Time
		var cfgRaw []byte
		if err := rows.Scan(&actID, &startsAt, &endsAt, &cfgRaw); err != nil {
			return nil, fmt.Errorf("scan flash discount activity: %w", err)
		}
		var cfg service.ActivityConfig
		if len(cfgRaw) > 0 {
			if err := json.Unmarshal(cfgRaw, &cfg); err != nil {
				continue
			}
		}
		for _, gd := range cfg.GroupDiscounts {
			if gd.GroupID <= 0 || gd.Multiplier <= 0 {
				continue
			}
			rules = append(rules, service.ActiveGroupDiscountRule{
				ActivityID: actID,
				GroupID:    gd.GroupID,
				Multiplier: gd.Multiplier,
				StartsAt:   startsAt,
				EndsAt:     endsAt,
			})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate flash discount rules: %w", err)
	}
	return rules, nil
}
