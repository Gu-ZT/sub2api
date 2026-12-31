package service

import (
	"context"
	"time"
)

const (
	ActivityTypeLottery       = "lottery"
	ActivityTypeUsageRanking  = "usage_ranking"
	ActivityTypeFlashDiscount = "flash_discount"

	ActivityStatusActive   = "active"
	ActivityStatusDisabled = "disabled"
	ActivityStatusSettling = "settling"
	ActivityStatusSettled  = "settled"

	LotteryModeRandomPool  = "random_pool"
	LotteryModeFixedAmount = "fixed_amount"
	LotteryModeTiered      = "tiered"

	ActivityRewardStatusPending = "pending"
	ActivityRewardStatusPaid    = "paid"
	ActivityRewardStatusFailed  = "failed"

	// DefaultRandomPoolFluctuation 拼手气默认波动系数，对应每人比例 0.5/n ~ 1.5/n。
	DefaultRandomPoolFluctuation = 0.5
	// DefaultRandomPoolMinAmount 拼手气默认最小包金额（$）。
	DefaultRandomPoolMinAmount = 0.01
)

// ActivityPrizeTier 定义一/二/三+等奖等级配置。
type ActivityPrizeTier struct {
	Rank   int     `json:"rank"`
	Name   string  `json:"name"`
	Count  int     `json:"count"`
	Amount float64 `json:"amount"`
}

// ActivityGroupDiscount 定义限时折扣活动中单个分组的倍率覆盖。
type ActivityGroupDiscount struct {
	GroupID    int64   `json:"group_id"`
	Multiplier float64 `json:"multiplier"`
}

// ActivityConfig 保存三类活动各自的配置字段。
type ActivityConfig struct {
	LotteryMode    string                  `json:"lottery_mode,omitempty"`
	WinnerCount    int                     `json:"winner_count,omitempty"`
	TotalAmount    float64                 `json:"total_amount,omitempty"`
	Fluctuation    *float64                `json:"fluctuation,omitempty"`
	MinAmount      float64                 `json:"min_amount,omitempty"`
	FixedAmount    float64                 `json:"fixed_amount,omitempty"`
	PrizeTiers     []ActivityPrizeTier     `json:"prize_tiers,omitempty"`
	GroupDiscounts []ActivityGroupDiscount `json:"group_discounts,omitempty"`
}

// ActivitySettlementSummary 记录活动结算统计摘要。
type ActivitySettlementSummary struct {
	ActiveUserCount int     `json:"active_user_count"`
	WinnerCount     int     `json:"winner_count"`
	PaidCount       int     `json:"paid_count"`
	FailedCount     int     `json:"failed_count"`
	TotalPaidAmount float64 `json:"total_paid_amount"`
}

// Activity 表示一条平台活动记录。
type Activity struct {
	ID                int64                      `json:"id"`
	Name              string                     `json:"name"`
	Description       string                     `json:"description"`
	Type              string                     `json:"type"`
	Status            string                     `json:"status"`
	GroupIDs          []int64                    `json:"group_ids"`
	StartsAt          time.Time                  `json:"starts_at"`
	EndsAt            time.Time                  `json:"ends_at"`
	Config            ActivityConfig             `json:"config"`
	SettledAt         *time.Time                 `json:"settled_at,omitempty"`
	SettlementSummary *ActivitySettlementSummary `json:"settlement_summary,omitempty"`
	CreatedBy         *int64                     `json:"created_by,omitempty"`
	CreatedAt         time.Time                  `json:"created_at"`
	UpdatedAt         time.Time                  `json:"updated_at"`
}

// ActivityReward 表示单条活动获奖与发奖记录。
type ActivityReward struct {
	ID           int64      `json:"id"`
	ActivityID   int64      `json:"activity_id"`
	UserID       int64      `json:"user_id"`
	Username     string     `json:"username"`
	AvatarURL    string     `json:"avatar_url"`
	Rank         int        `json:"rank"`
	TierName     string     `json:"tier_name"`
	Amount       float64    `json:"amount"`
	UsageCost    float64    `json:"usage_cost"`
	Status       string     `json:"status"`
	ErrorMessage string     `json:"error_message,omitempty"`
	PaidAt       *time.Time `json:"paid_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

// ActivityActiveUser 表示活动时间窗内在目标分组有实付消费的活跃用户。
type ActivityActiveUser struct {
	UserID    int64
	Username  string
	AvatarURL string
	UsageCost float64
}

// ActiveGroupDiscountRule 表示一条生效中或待生效的限时折扣分组规则。
type ActiveGroupDiscountRule struct {
	ActivityID int64
	GroupID    int64
	Multiplier float64
	StartsAt   time.Time
	EndsAt     time.Time
}

// ActivityListFilter 管理后台列表筛选条件。
type ActivityListFilter struct {
	Type   string
	Status string
}

// ActivityWriteInput 创建/更新活动的输入结构。
type ActivityWriteInput struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Type        string         `json:"type"`
	Status      string         `json:"status"`
	GroupIDs    []int64        `json:"group_ids"`
	StartsAt    time.Time      `json:"starts_at"`
	EndsAt      time.Time      `json:"ends_at"`
	Config      ActivityConfig `json:"config"`
	ActorID     int64          `json:"-"`
}

// ActivityGroupBrief 返回给前端的分组简要信息。
type ActivityGroupBrief struct {
	ID         int64    `json:"id"`
	Name       string   `json:"name"`
	Platform   string   `json:"platform"`
	Multiplier *float64 `json:"multiplier,omitempty"`
}

// PublicActivityWinner 返回给普通用户的脱敏获奖信息，严禁包含邮箱与内部用户 ID。
type PublicActivityWinner struct {
	Username  string  `json:"username"`
	AvatarURL string  `json:"avatar_url"`
	Rank      int     `json:"rank"`
	TierName  string  `json:"tier_name"`
	Amount    float64 `json:"amount"`
}

// PublicActivitySummary 用户活动卡片视图。
type PublicActivitySummary struct {
	ID          int64                `json:"id"`
	Name        string               `json:"name"`
	Description string               `json:"description"`
	Type        string               `json:"type"`
	Status      string               `json:"status"`
	StartsAt    time.Time            `json:"starts_at"`
	EndsAt      time.Time            `json:"ends_at"`
	Config      ActivityConfig       `json:"config"`
	Groups      []ActivityGroupBrief `json:"groups"`
	Settled     bool                 `json:"settled"`
}

// PublicActivityParticipant 表示活动详情页中的脱敏参与/实时排名条目。
// 严禁包含邮箱与内部用户 ID；UsageCost 仅对管理员返回。
type PublicActivityParticipant struct {
	Username      string   `json:"username"`
	AvatarURL     string   `json:"avatar_url"`
	Rank          int      `json:"rank,omitempty"`
	IsCurrentUser bool     `json:"is_current_user,omitempty"`
	UsageCost     *float64 `json:"usage_cost,omitempty"`
}

// PublicActivityParticipation 表示活动详情页的参与情况与实时排名汇总。
type PublicActivityParticipation struct {
	ParticipantCount     int                         `json:"participant_count"`
	CurrentUserJoined    bool                        `json:"current_user_joined"`
	CurrentUserRank      int                         `json:"current_user_rank,omitempty"`
	CurrentUserUsageCost *float64                    `json:"current_user_usage_cost,omitempty"`
	TotalUsageCost       *float64                    `json:"total_usage_cost,omitempty"`
	Participants         []PublicActivityParticipant `json:"participants"`
}

// PublicActivityDetail 用户活动详情弹窗视图。
type PublicActivityDetail struct {
	PublicActivitySummary
	Winners       []PublicActivityWinner       `json:"winners"`
	Participation *PublicActivityParticipation `json:"participation,omitempty"`
}

// ActivityRepository 持久化活动与奖励明细。
type ActivityRepository interface {
	Create(ctx context.Context, activity *Activity) error
	Update(ctx context.Context, activity *Activity) error
	Delete(ctx context.Context, id int64) error
	GetByID(ctx context.Context, id int64) (*Activity, error)
	List(ctx context.Context, filter ActivityListFilter) ([]Activity, error)
	ListVisibleCandidates(ctx context.Context) ([]Activity, error)
	ListDueUnsettled(ctx context.Context, now time.Time) ([]Activity, error)
	ClaimForSettlement(ctx context.Context, id int64) (bool, error)
	MarkSettled(ctx context.Context, id int64, settledAt time.Time, summary *ActivitySettlementSummary) error
	RevertSettlingToActive(ctx context.Context, id int64) error
	ListActiveUsersUsageByGroups(ctx context.Context, groupIDs []int64, startsAt, endsAt time.Time) ([]ActivityActiveUser, error)
	InsertRewardsIgnoreConflict(ctx context.Context, rewards []ActivityReward) error
	ListRewardsByActivityID(ctx context.Context, activityID int64) ([]ActivityReward, error)
	MarkRewardPaid(ctx context.Context, rewardID int64, paidAt time.Time) error
	MarkRewardFailed(ctx context.Context, rewardID int64, errMsg string) error
	ListActiveFlashDiscountRules(ctx context.Context, now time.Time) ([]ActiveGroupDiscountRule, error)
}
