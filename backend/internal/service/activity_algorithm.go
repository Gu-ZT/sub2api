package service

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

func roundToCentsFloat(v float64) float64 {
	return math.Round(v*100) / 100
}

func dedupePositiveIDs(ids []int64) []int64 {
	seen := make(map[int64]struct{}, len(ids))
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func normalizePrizeTiers(tiers []ActivityPrizeTier) ([]ActivityPrizeTier, error) {
	if len(tiers) == 0 {
		return nil, infraerrors.BadRequest("INVALID_ACTIVITY", "at least one prize tier is required")
	}
	out := make([]ActivityPrizeTier, 0, len(tiers))
	for i, tier := range tiers {
		name := strings.TrimSpace(tier.Name)
		if name == "" {
			return nil, infraerrors.BadRequest("INVALID_ACTIVITY", fmt.Sprintf("prize tier %d name is required", i+1))
		}
		if tier.Count < 1 {
			return nil, infraerrors.BadRequest("INVALID_ACTIVITY", fmt.Sprintf("prize tier %q count must be >= 1", name))
		}
		if math.IsNaN(tier.Amount) || math.IsInf(tier.Amount, 0) || tier.Amount <= 0 {
			return nil, infraerrors.BadRequest("INVALID_ACTIVITY", fmt.Sprintf("prize tier %q amount must be > 0", name))
		}
		out = append(out, ActivityPrizeTier{
			Rank:   i + 1,
			Name:   name,
			Count:  tier.Count,
			Amount: roundToCentsFloat(tier.Amount),
		})
	}
	return out, nil
}

// ValidateAndNormalizeActivityInput 校验并归一化创建或更新活动的参数。
func ValidateAndNormalizeActivityInput(in *ActivityWriteInput) (*ActivityWriteInput, error) {
	if in == nil {
		return nil, infraerrors.BadRequest("INVALID_ACTIVITY", "activity payload is required")
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, infraerrors.BadRequest("INVALID_ACTIVITY", "activity name is required")
	}
	if len([]rune(name)) > 200 {
		return nil, infraerrors.BadRequest("INVALID_ACTIVITY", "activity name must be at most 200 characters")
	}
	if in.StartsAt.IsZero() || in.EndsAt.IsZero() || !in.EndsAt.After(in.StartsAt) {
		return nil, infraerrors.BadRequest("INVALID_ACTIVITY", "ends_at must be after starts_at")
	}

	status := strings.TrimSpace(in.Status)
	if status == "" {
		status = ActivityStatusActive
	}
	if status != ActivityStatusActive && status != ActivityStatusDisabled {
		return nil, infraerrors.BadRequest("INVALID_ACTIVITY", "status must be active or disabled")
	}

	out := &ActivityWriteInput{
		Name:        name,
		Description: strings.TrimSpace(in.Description),
		Type:        strings.TrimSpace(in.Type),
		Status:      status,
		StartsAt:    in.StartsAt.UTC(),
		EndsAt:      in.EndsAt.UTC(),
		ActorID:     in.ActorID,
	}

	switch out.Type {
	case ActivityTypeLottery:
		groupIDs := dedupePositiveIDs(in.GroupIDs)
		if len(groupIDs) == 0 {
			return nil, infraerrors.BadRequest("INVALID_ACTIVITY", "at least one group must be selected")
		}
		out.GroupIDs = groupIDs
		mode := strings.TrimSpace(in.Config.LotteryMode)
		switch mode {
		case LotteryModeRandomPool:
			if in.Config.WinnerCount < 1 {
				return nil, infraerrors.BadRequest("INVALID_ACTIVITY", "winner_count must be >= 1")
			}
			totalCents := math.Round(in.Config.TotalAmount * 100)
			if math.IsNaN(in.Config.TotalAmount) || math.IsInf(in.Config.TotalAmount, 0) || totalCents < float64(in.Config.WinnerCount) {
				return nil, infraerrors.BadRequest("INVALID_ACTIVITY", "total_amount must allow at least 0.01 per winner")
			}
			fluctuation := DefaultRandomPoolFluctuation
			if in.Config.Fluctuation != nil {
				fluctuation = *in.Config.Fluctuation
			}
			if math.IsNaN(fluctuation) || math.IsInf(fluctuation, 0) || fluctuation < 0 || fluctuation >= 1 {
				return nil, infraerrors.BadRequest("INVALID_ACTIVITY", "fluctuation must be >= 0 and < 1")
			}
			xInt := int64(math.Round(fluctuation * 10000))
			if xInt >= 10000 {
				return nil, infraerrors.BadRequest("INVALID_ACTIVITY", "fluctuation must be < 1 (max 0.9999)")
			}
			minAmount := in.Config.MinAmount
			if math.IsNaN(minAmount) || math.IsInf(minAmount, 0) || minAmount < 0 {
				return nil, infraerrors.BadRequest("INVALID_ACTIVITY", "min_amount must be >= 0")
			}
			if minAmount == 0 {
				minAmount = DefaultRandomPoolMinAmount
			}
			minCents := int64(math.Round(minAmount * 100))
			if minCents < 1 {
				return nil, infraerrors.BadRequest("INVALID_ACTIVITY", "min_amount must be >= 0.01")
			}
			if minCents*int64(in.Config.WinnerCount) > int64(totalCents) {
				return nil, infraerrors.BadRequest("INVALID_ACTIVITY", "min_amount * winner_count must be <= total_amount")
			}
			normalizedFluctuation := float64(xInt) / 10000
			out.Config = ActivityConfig{
				LotteryMode: mode,
				WinnerCount: in.Config.WinnerCount,
				TotalAmount: roundToCentsFloat(in.Config.TotalAmount),
				Fluctuation: &normalizedFluctuation,
				MinAmount:   float64(minCents) / 100,
			}
		case LotteryModeFixedAmount:
			if in.Config.WinnerCount < 1 {
				return nil, infraerrors.BadRequest("INVALID_ACTIVITY", "winner_count must be >= 1")
			}
			if math.IsNaN(in.Config.FixedAmount) || math.IsInf(in.Config.FixedAmount, 0) || in.Config.FixedAmount <= 0 {
				return nil, infraerrors.BadRequest("INVALID_ACTIVITY", "fixed_amount must be > 0")
			}
			out.Config = ActivityConfig{
				LotteryMode: mode,
				WinnerCount: in.Config.WinnerCount,
				FixedAmount: roundToCentsFloat(in.Config.FixedAmount),
			}
		case LotteryModeTiered:
			tiers, err := normalizePrizeTiers(in.Config.PrizeTiers)
			if err != nil {
				return nil, err
			}
			out.Config = ActivityConfig{
				LotteryMode: mode,
				PrizeTiers:  tiers,
			}
		default:
			return nil, infraerrors.BadRequest("INVALID_ACTIVITY", "invalid lottery_mode")
		}

	case ActivityTypeUsageRanking:
		groupIDs := dedupePositiveIDs(in.GroupIDs)
		if len(groupIDs) == 0 {
			return nil, infraerrors.BadRequest("INVALID_ACTIVITY", "at least one group must be selected")
		}
		tiers, err := normalizePrizeTiers(in.Config.PrizeTiers)
		if err != nil {
			return nil, err
		}
		out.GroupIDs = groupIDs
		out.Config = ActivityConfig{
			PrizeTiers: tiers,
		}

	case ActivityTypeFlashDiscount:
		if len(in.Config.GroupDiscounts) == 0 {
			return nil, infraerrors.BadRequest("INVALID_ACTIVITY", "at least one group discount is required")
		}
		seen := make(map[int64]struct{}, len(in.Config.GroupDiscounts))
		discounts := make([]ActivityGroupDiscount, 0, len(in.Config.GroupDiscounts))
		groupIDs := make([]int64, 0, len(in.Config.GroupDiscounts))
		for _, gd := range in.Config.GroupDiscounts {
			if gd.GroupID <= 0 {
				return nil, infraerrors.BadRequest("INVALID_ACTIVITY", "group_id must be > 0")
			}
			if _, ok := seen[gd.GroupID]; ok {
				continue
			}
			if math.IsNaN(gd.Multiplier) || math.IsInf(gd.Multiplier, 0) || gd.Multiplier <= 0 {
				return nil, infraerrors.BadRequest("INVALID_ACTIVITY", fmt.Sprintf("discount multiplier must be > 0 (group_id=%d)", gd.GroupID))
			}
			seen[gd.GroupID] = struct{}{}
			groupIDs = append(groupIDs, gd.GroupID)
			discounts = append(discounts, ActivityGroupDiscount{
				GroupID:    gd.GroupID,
				Multiplier: gd.Multiplier,
			})
		}
		out.GroupIDs = groupIDs
		out.Config = ActivityConfig{
			GroupDiscounts: discounts,
		}

	default:
		return nil, infraerrors.BadRequest("INVALID_ACTIVITY", "invalid activity type")
	}

	return out, nil
}

// cryptoRandFloat64 使用 crypto/rand 生成 [0, 1) 的均匀分布随机数。
func cryptoRandFloat64() float64 {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return 0.5
	}
	v := binary.LittleEndian.Uint64(b[:]) >> 11
	return float64(v) / (1 << 53)
}

func cryptoRandIntn(n int) int {
	if n <= 1 {
		return 0
	}
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return 0
	}
	return int(binary.LittleEndian.Uint64(b[:]) % uint64(n))
}

// cryptoShuffleUsers 使用 Fisher-Yates 算法对活跃用户进行真随机洗牌，返回副本。
func cryptoShuffleUsers(users []ActivityActiveUser) []ActivityActiveUser {
	copied := make([]ActivityActiveUser, len(users))
	copy(copied, users)
	for i := len(copied) - 1; i > 0; i-- {
		j := cryptoRandIntn(i + 1)
		copied[i], copied[j] = copied[j], copied[i]
	}
	return copied
}

// SplitRandomPool 按剩余总金额 M、剩余数量 n、波动系数万分比 x_int（0 <= x_int < 10000）与最小包 y 进行分配。
// 每步严格按整数分计算：
//
//	low  = max(y, (10000 - x_int) * M // (10000 * n))
//	high = min((10000 + x_int) * M // (10000 * n), M - (n - 1) * y)
//
// 最后一人拿完剩余全部，保证总额严格守恒。
func SplitRandomPool(totalAmount float64, count int, fluctuation float64, minAmount float64, nextFloat func() float64) []float64 {
	if count <= 0 || totalAmount <= 0 || math.IsNaN(totalAmount) || math.IsInf(totalAmount, 0) {
		return nil
	}
	totalCents := int64(math.Round(totalAmount * 100))
	if totalCents <= 0 {
		return nil
	}
	if count == 1 {
		return []float64{float64(totalCents) / 100}
	}
	if math.IsNaN(fluctuation) || math.IsInf(fluctuation, 0) {
		fluctuation = DefaultRandomPoolFluctuation
	}
	xInt := int64(math.Round(fluctuation * 10000))
	if xInt < 0 {
		xInt = 0
	}
	if xInt >= 10000 {
		xInt = 9999
	}
	if math.IsNaN(minAmount) || math.IsInf(minAmount, 0) || minAmount <= 0 {
		minAmount = DefaultRandomPoolMinAmount
	}
	minCents := int64(math.Round(minAmount * 100))
	if minCents < 1 {
		minCents = 1
	}
	if minCents*int64(count) > totalCents {
		minCents = totalCents / int64(count)
	}
	if nextFloat == nil {
		nextFloat = cryptoRandFloat64
	}

	result := make([]float64, count)
	remaining := totalCents
	for i := 0; i < count-1; i++ {
		n := int64(count - i)
		M := remaining

		low := (10000 - xInt) * M / (10000 * n)
		if minCents > low {
			low = minCents
		}
		high := (10000 + xInt) * M / (10000 * n)
		maxAllowed := M - (n-1)*minCents
		if maxAllowed < high {
			high = maxAllowed
		}
		if low > high {
			low = high
		}

		r := nextFloat()
		if r < 0 {
			r = 0
		}
		if r > 1 {
			r = 1
		}
		pick := low + int64(math.Floor(float64(high-low+1)*r))
		if pick < low {
			pick = low
		}
		if pick > high {
			pick = high
		}
		result[i] = float64(pick) / 100
		remaining -= pick
	}
	result[count-1] = float64(remaining) / 100
	return result
}

// ComputeLotteryRewards 根据抽奖模式从活跃用户中不放回抽取获奖者并生成奖励列表。
func ComputeLotteryRewards(
	cfg ActivityConfig,
	activeUsers []ActivityActiveUser,
	randFloat func() float64,
	shuffle func([]ActivityActiveUser) []ActivityActiveUser,
) []ActivityReward {
	if len(activeUsers) == 0 {
		return nil
	}
	if shuffle == nil {
		shuffle = cryptoShuffleUsers
	}
	pool := shuffle(activeUsers)

	switch cfg.LotteryMode {
	case LotteryModeRandomPool:
		n := cfg.WinnerCount
		if n <= 0 {
			return nil
		}
		if n > len(pool) {
			n = len(pool)
		}
		fluctuation := DefaultRandomPoolFluctuation
		if cfg.Fluctuation != nil {
			fluctuation = *cfg.Fluctuation
		}
		minAmount := cfg.MinAmount
		if minAmount <= 0 {
			minAmount = DefaultRandomPoolMinAmount
		}
		amounts := SplitRandomPool(cfg.TotalAmount, n, fluctuation, minAmount, randFloat)
		rewards := make([]ActivityReward, 0, len(amounts))
		for i, amount := range amounts {
			u := pool[i]
			rewards = append(rewards, ActivityReward{
				UserID:    u.UserID,
				Username:  u.Username,
				AvatarURL: u.AvatarURL,
				Amount:    amount,
				UsageCost: u.UsageCost,
				Status:    ActivityRewardStatusPending,
			})
		}
		sort.SliceStable(rewards, func(i, j int) bool {
			return rewards[i].Amount > rewards[j].Amount
		})
		for i := range rewards {
			rewards[i].Rank = i + 1
		}
		return rewards

	case LotteryModeFixedAmount:
		n := cfg.WinnerCount
		if n <= 0 || cfg.FixedAmount <= 0 {
			return nil
		}
		if n > len(pool) {
			n = len(pool)
		}
		rewards := make([]ActivityReward, 0, n)
		for i := 0; i < n; i++ {
			u := pool[i]
			rewards = append(rewards, ActivityReward{
				UserID:    u.UserID,
				Username:  u.Username,
				AvatarURL: u.AvatarURL,
				Rank:      i + 1,
				Amount:    roundToCentsFloat(cfg.FixedAmount),
				UsageCost: u.UsageCost,
				Status:    ActivityRewardStatusPending,
			})
		}
		return rewards

	case LotteryModeTiered:
		tiers := make([]ActivityPrizeTier, len(cfg.PrizeTiers))
		copy(tiers, cfg.PrizeTiers)
		sort.Slice(tiers, func(i, j int) bool {
			return tiers[i].Rank < tiers[j].Rank
		})
		rewards := make([]ActivityReward, 0)
		idx := 0
		for _, tier := range tiers {
			for k := 0; k < tier.Count && idx < len(pool); k++ {
				u := pool[idx]
				rewards = append(rewards, ActivityReward{
					UserID:    u.UserID,
					Username:  u.Username,
					AvatarURL: u.AvatarURL,
					Rank:      tier.Rank,
					TierName:  tier.Name,
					Amount:    roundToCentsFloat(tier.Amount),
					UsageCost: u.UsageCost,
					Status:    ActivityRewardStatusPending,
				})
				idx++
			}
			if idx >= len(pool) {
				break
			}
		}
		return rewards

	default:
		return nil
	}
}

// ComputeUsageRankingRewards 按实付消费金额降序（同金额按 UserID 升序）分配等级奖励。
func ComputeUsageRankingRewards(cfg ActivityConfig, users []ActivityActiveUser) []ActivityReward {
	if len(users) == 0 || len(cfg.PrizeTiers) == 0 {
		return nil
	}
	ranked := make([]ActivityActiveUser, len(users))
	copy(ranked, users)
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].UsageCost != ranked[j].UsageCost {
			return ranked[i].UsageCost > ranked[j].UsageCost
		}
		return ranked[i].UserID < ranked[j].UserID
	})

	tiers := make([]ActivityPrizeTier, len(cfg.PrizeTiers))
	copy(tiers, cfg.PrizeTiers)
	sort.Slice(tiers, func(i, j int) bool {
		return tiers[i].Rank < tiers[j].Rank
	})

	rewards := make([]ActivityReward, 0)
	idx := 0
	for _, tier := range tiers {
		for k := 0; k < tier.Count && idx < len(ranked); k++ {
			u := ranked[idx]
			rewards = append(rewards, ActivityReward{
				UserID:    u.UserID,
				Username:  u.Username,
				AvatarURL: u.AvatarURL,
				Rank:      tier.Rank,
				TierName:  tier.Name,
				Amount:    roundToCentsFloat(tier.Amount),
				UsageCost: u.UsageCost,
				Status:    ActivityRewardStatusPending,
			})
			idx++
		}
		if idx >= len(ranked) {
			break
		}
	}
	return rewards
}

// ResolveBestDiscountMultiplier 返回指定分组在目标时刻最优惠（最低）的生效折扣倍率；无命中时返回 1。
func ResolveBestDiscountMultiplier(rules []ActiveGroupDiscountRule, groupID int64, at time.Time) float64 {
	if groupID <= 0 || len(rules) == 0 {
		return 1.0
	}
	best := 0.0
	found := false
	for _, r := range rules {
		if r.GroupID != groupID || r.Multiplier <= 0 {
			continue
		}
		if at.Before(r.StartsAt) || !at.Before(r.EndsAt) {
			continue
		}
		if !found || r.Multiplier < best {
			best = r.Multiplier
			found = true
		}
	}
	if !found {
		return 1.0
	}
	return best
}

func formatActivityDisplayName(username string, userID int64) string {
	trimmed := strings.TrimSpace(username)
	if trimmed == "" {
		return fmt.Sprintf("用户 #%d", userID)
	}
	return trimmed
}

func roundUsageCost(v float64) float64 {
	return math.Round(v*1e6) / 1e6
}

// BuildActivityParticipation 构造活动详情页的参与情况与实时排名视图。
// 普通用户不会收到任何具体用量字段；非排名活动对普通用户按显示名排序以避免隐式泄露消费高低。
func BuildActivityParticipation(
	actType string,
	activeUsers []ActivityActiveUser,
	currentUserID int64,
	isAdmin bool,
	limit int,
) *PublicActivityParticipation {
	out := &PublicActivityParticipation{
		ParticipantCount: len(activeUsers),
		Participants:     make([]PublicActivityParticipant, 0),
	}
	if len(activeUsers) == 0 {
		if isAdmin {
			zero := 0.0
			out.TotalUsageCost = &zero
		}
		return out
	}

	byUsage := make([]ActivityActiveUser, len(activeUsers))
	copy(byUsage, activeUsers)
	sort.SliceStable(byUsage, func(i, j int) bool {
		if byUsage[i].UsageCost != byUsage[j].UsageCost {
			return byUsage[i].UsageCost > byUsage[j].UsageCost
		}
		return byUsage[i].UserID < byUsage[j].UserID
	})

	totalUsage := 0.0
	for i, u := range byUsage {
		totalUsage += u.UsageCost
		if currentUserID > 0 && u.UserID == currentUserID {
			out.CurrentUserJoined = true
			if actType == ActivityTypeUsageRanking {
				out.CurrentUserRank = i + 1
			}
			if isAdmin {
				cost := roundUsageCost(u.UsageCost)
				out.CurrentUserUsageCost = &cost
			}
		}
	}
	if isAdmin {
		total := roundUsageCost(totalUsage)
		out.TotalUsageCost = &total
	}

	ordered := byUsage
	if actType != ActivityTypeUsageRanking && !isAdmin {
		// 非用量排名活动向普通用户展示时按显示名升序，避免通过顺序泄露消费高低。
		ordered = make([]ActivityActiveUser, len(byUsage))
		copy(ordered, byUsage)
		sort.SliceStable(ordered, func(i, j int) bool {
			ni := strings.ToLower(formatActivityDisplayName(ordered[i].Username, ordered[i].UserID))
			nj := strings.ToLower(formatActivityDisplayName(ordered[j].Username, ordered[j].UserID))
			if ni != nj {
				return ni < nj
			}
			return ordered[i].UserID < ordered[j].UserID
		})
	}

	shown := len(ordered)
	if limit > 0 && shown > limit {
		shown = limit
	}
	participants := make([]PublicActivityParticipant, 0, shown)
	for i := 0; i < shown; i++ {
		u := ordered[i]
		item := PublicActivityParticipant{
			Username:      formatActivityDisplayName(u.Username, u.UserID),
			AvatarURL:     u.AvatarURL,
			IsCurrentUser: currentUserID > 0 && u.UserID == currentUserID,
		}
		if actType == ActivityTypeUsageRanking {
			item.Rank = i + 1
		}
		if isAdmin {
			cost := roundUsageCost(u.UsageCost)
			item.UsageCost = &cost
		}
		participants = append(participants, item)
	}
	out.Participants = participants
	return out
}
