-- 邀请码用户预设配置：生成邀请码时可提前配置注册用户的资料、限额、自定义属性与分组倍率。
-- 删除兑换码时通过外键级联清理。
CREATE TABLE IF NOT EXISTS redeem_code_invitation_presets (
    redeem_code_id BIGINT PRIMARY KEY REFERENCES redeem_codes(id) ON DELETE CASCADE,
    preset JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
