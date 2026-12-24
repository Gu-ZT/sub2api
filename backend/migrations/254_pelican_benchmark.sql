-- Pelican Benchmark ("鹈鹕测智"): group-level schedule config & test results.
-- Kept in dedicated tables to avoid altering upstream groups/accounts schema.

CREATE TABLE IF NOT EXISTS pelican_group_configs (
    group_id BIGINT PRIMARY KEY REFERENCES groups(id) ON DELETE CASCADE,
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    interval_minutes INT NOT NULL DEFAULT 120,
    jitter_percent INT NOT NULL DEFAULT 20,
    sample_count INT NOT NULL DEFAULT 2,
    model_id VARCHAR(128) NOT NULL DEFAULT '',
    reasoning_effort VARCHAR(32) NOT NULL DEFAULT '',
    last_run_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS pelican_test_results (
    id BIGSERIAL PRIMARY KEY,
    group_id BIGINT NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    account_id BIGINT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    platform VARCHAR(64) NOT NULL DEFAULT '',
    model_id VARCHAR(128) NOT NULL DEFAULT '',
    reasoning_effort VARCHAR(32) NOT NULL DEFAULT '',
    svg_content TEXT NOT NULL DEFAULT '',
    screenshot_data_url TEXT NOT NULL DEFAULT '',
    disable_account BOOLEAN NOT NULL DEFAULT FALSE,
    reason TEXT NOT NULL DEFAULT '',
    status VARCHAR(32) NOT NULL DEFAULT 'success',
    error_message TEXT NOT NULL DEFAULT '',
    duration_ms INT NOT NULL DEFAULT 0,
    input_tokens INT NOT NULL DEFAULT 0,
    output_tokens INT NOT NULL DEFAULT 0,
    total_tokens INT NOT NULL DEFAULT 0,
    account_name VARCHAR(255) NOT NULL DEFAULT '',
    account_email VARCHAR(255) NOT NULL DEFAULT '',
    account_usage_snapshot JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_pelican_results_group_created
    ON pelican_test_results (group_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_pelican_results_account_created
    ON pelican_test_results (account_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_pelican_results_created_at
    ON pelican_test_results (created_at DESC);
