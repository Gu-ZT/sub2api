-- 活动系统：支持抽奖活动、用量排名活动与限时折扣活动。
CREATE TABLE IF NOT EXISTS activities (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    type VARCHAR(32) NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'active',
    group_ids BIGINT[] NOT NULL DEFAULT '{}',
    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NOT NULL,
    config JSONB NOT NULL DEFAULT '{}',
    settled_at TIMESTAMPTZ,
    settlement_summary JSONB,
    created_by BIGINT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_activities_type_status_time
    ON activities (type, status, starts_at, ends_at);

-- 活动奖励明细：唯一约束 (activity_id, user_id) 保证单人单活动最多中奖一次并防重复发奖。
CREATE TABLE IF NOT EXISTS activity_rewards (
    id BIGSERIAL PRIMARY KEY,
    activity_id BIGINT NOT NULL REFERENCES activities(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    rank INT NOT NULL DEFAULT 0,
    tier_name VARCHAR(100) NOT NULL DEFAULT '',
    amount DECIMAL(20, 8) NOT NULL DEFAULT 0,
    usage_cost DECIMAL(20, 8) NOT NULL DEFAULT 0,
    status VARCHAR(32) NOT NULL DEFAULT 'pending',
    error_message TEXT NOT NULL DEFAULT '',
    paid_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (activity_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_activity_rewards_activity_rank
    ON activity_rewards (activity_id, rank, id);
