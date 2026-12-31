export type ActivityType = 'lottery' | 'usage_ranking' | 'flash_discount'
export type ActivityStatus = 'active' | 'disabled' | 'settling' | 'settled'
export type ActivityLotteryMode = 'random_pool' | 'fixed_amount' | 'tiered'
export type ActivityRewardStatus = 'pending' | 'paid' | 'failed'

export interface ActivityPrizeTier {
  rank: number
  name: string
  count: number
  amount: number
}

export interface ActivityGroupDiscount {
  group_id: number
  multiplier: number
}

export interface ActivityConfig {
  lottery_mode?: ActivityLotteryMode
  winner_count?: number
  total_amount?: number
  fluctuation?: number
  min_amount?: number
  fixed_amount?: number
  prize_tiers?: ActivityPrizeTier[]
  group_discounts?: ActivityGroupDiscount[]
}

export interface ActivitySettlementSummary {
  active_user_count: number
  winner_count: number
  paid_count: number
  failed_count: number
  total_paid_amount: number
}

export interface Activity {
  id: number
  name: string
  description: string
  type: ActivityType
  status: ActivityStatus
  group_ids: number[]
  starts_at: string
  ends_at: string
  config: ActivityConfig
  settled_at?: string | null
  settlement_summary?: ActivitySettlementSummary | null
  created_by?: number | null
  created_at: string
  updated_at: string
}

export interface ActivityWritePayload {
  name: string
  description: string
  type: ActivityType
  status: 'active' | 'disabled'
  group_ids: number[]
  starts_at: string
  ends_at: string
  config: ActivityConfig
}

export interface ActivityReward {
  id: number
  activity_id: number
  user_id: number
  username: string
  avatar_url: string
  rank: number
  tier_name: string
  amount: number
  usage_cost: number
  status: ActivityRewardStatus
  error_message?: string
  paid_at?: string | null
  created_at: string
}

export interface ActivityGroupBrief {
  id: number
  name: string
  platform: string
  multiplier?: number
}

/** 用户侧脱敏获奖信息，不含邮箱与内部用户 ID。 */
export interface PublicActivityWinner {
  username: string
  avatar_url: string
  rank: number
  tier_name: string
  amount: number
}

export interface PublicActivitySummary {
  id: number
  name: string
  description: string
  type: ActivityType
  status: ActivityStatus
  starts_at: string
  ends_at: string
  config: ActivityConfig
  groups: ActivityGroupBrief[]
  settled: boolean
}

/** 活动详情页中的脱敏参与/实时排名条目；usage_cost 仅对管理员返回。 */
export interface PublicActivityParticipant {
  username: string
  avatar_url: string
  rank?: number
  is_current_user?: boolean
  usage_cost?: number
}

export interface PublicActivityParticipation {
  participant_count: number
  current_user_joined: boolean
  current_user_rank?: number
  current_user_usage_cost?: number
  total_usage_cost?: number
  participants: PublicActivityParticipant[]
}

export interface PublicActivityDetail extends PublicActivitySummary {
  winners: PublicActivityWinner[]
  participation?: PublicActivityParticipation
}
