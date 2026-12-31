package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

type invitationPresetRepository struct {
	sql sqlExecutor
}

// NewInvitationPresetRepository 创建邀请码用户预设仓储。
func NewInvitationPresetRepository(sqlDB *sql.DB) service.InvitationPresetRepository {
	return &invitationPresetRepository{sql: sqlDB}
}

func (r *invitationPresetRepository) SaveBatch(ctx context.Context, redeemCodeIDs []int64, preset *service.InvitationUserPreset) error {
	if len(redeemCodeIDs) == 0 || preset == nil || preset.IsEmpty() {
		return nil
	}
	payload, err := json.Marshal(preset)
	if err != nil {
		return fmt.Errorf("marshal invitation preset: %w", err)
	}
	now := time.Now().UTC()
	_, err = r.sql.ExecContext(ctx, `
		INSERT INTO redeem_code_invitation_presets (redeem_code_id, preset, created_at, updated_at)
		SELECT t.id, $1::jsonb, $2, $2
		FROM unnest($3::bigint[]) AS t(id)
		ON CONFLICT (redeem_code_id)
		DO UPDATE SET preset = EXCLUDED.preset, updated_at = EXCLUDED.updated_at
	`, string(payload), now, pq.Array(redeemCodeIDs))
	if err != nil {
		return fmt.Errorf("save invitation presets: %w", err)
	}
	return nil
}

func (r *invitationPresetRepository) GetByRedeemCodeID(ctx context.Context, redeemCodeID int64) (*service.InvitationUserPreset, error) {
	if redeemCodeID <= 0 {
		return nil, nil
	}
	rows, err := r.sql.QueryContext(ctx, `
		SELECT preset
		FROM redeem_code_invitation_presets
		WHERE redeem_code_id = $1
	`, redeemCodeID)
	if err != nil {
		return nil, fmt.Errorf("get invitation preset: %w", err)
	}
	defer func() { _ = rows.Close() }()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("get invitation preset: %w", err)
		}
		return nil, nil
	}
	var raw []byte
	if err := rows.Scan(&raw); err != nil {
		return nil, fmt.Errorf("scan invitation preset: %w", err)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get invitation preset: %w", err)
	}
	var preset service.InvitationUserPreset
	if err := json.Unmarshal(raw, &preset); err != nil {
		return nil, fmt.Errorf("unmarshal invitation preset: %w", err)
	}
	if preset.IsEmpty() {
		return nil, nil
	}
	return &preset, nil
}

func (r *invitationPresetRepository) GetByRedeemCodeIDs(ctx context.Context, redeemCodeIDs []int64) (map[int64]*service.InvitationUserPreset, error) {
	result := make(map[int64]*service.InvitationUserPreset)
	if len(redeemCodeIDs) == 0 {
		return result, nil
	}
	rows, err := r.sql.QueryContext(ctx, `
		SELECT redeem_code_id, preset
		FROM redeem_code_invitation_presets
		WHERE redeem_code_id = ANY($1)
	`, pq.Array(redeemCodeIDs))
	if err != nil {
		return nil, fmt.Errorf("list invitation presets: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var codeID int64
		var raw []byte
		if err := rows.Scan(&codeID, &raw); err != nil {
			return nil, fmt.Errorf("scan invitation preset: %w", err)
		}
		var preset service.InvitationUserPreset
		if err := json.Unmarshal(raw, &preset); err != nil {
			return nil, fmt.Errorf("unmarshal invitation preset for code %d: %w", codeID, err)
		}
		if !preset.IsEmpty() {
			result[codeID] = &preset
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate invitation presets: %w", err)
	}
	return result, nil
}
