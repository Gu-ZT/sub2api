package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

// ErrActivityNotFound 表示目标活动不存在。
var ErrActivityNotFound = infraerrors.NotFound("ACTIVITY_NOT_FOUND", "activity not found")

const (
	activityDiscountCacheTTL       = 10 * time.Second
	activityDetailParticipantLimit = 100
)

// ActivityService 负责活动管理、用户可见性过滤、奖励结算发放及限时折扣倍率缓存解析。
type ActivityService struct {
	repo                ActivityRepository
	groupRepo           GroupRepository
	userRepo            UserRepository
	redeemCodeRepo      RedeemCodeRepository
	billingCacheService *BillingCacheService
	apiKeyService       *APIKeyService

	discountMu       sync.RWMutex
	discountRules    []ActiveGroupDiscountRule
	discountLoadedAt time.Time
	discountLoading  bool
}

// NewActivityService 创建活动服务实例并注册全局分组活动折扣倍率钩子。
func NewActivityService(
	repo ActivityRepository,
	groupRepo GroupRepository,
	userRepo UserRepository,
	redeemCodeRepo RedeemCodeRepository,
	billingCacheService *BillingCacheService,
	apiKeyService *APIKeyService,
) *ActivityService {
	svc := &ActivityService{
		repo:                repo,
		groupRepo:           groupRepo,
		userRepo:            userRepo,
		redeemCodeRepo:      redeemCodeRepo,
		billingCacheService: billingCacheService,
		apiKeyService:       apiKeyService,
	}
	SetActiveGroupDiscountResolver(svc.ResolveGroupDiscountMultiplier)
	return svc
}

func (s *ActivityService) invalidateDiscountCache() {
	if s == nil {
		return
	}
	s.discountMu.Lock()
	s.discountLoadedAt = time.Time{}
	s.discountRules = nil
	s.discountMu.Unlock()
}

// ResolveGroupDiscountMultiplier 返回分组在指定时刻最优惠的生效限时折扣倍率。
// 缓存过期时同步刷新；刷新失败沿用旧快照或回退 1.0，避免影响正常网关计费。
func (s *ActivityService) ResolveGroupDiscountMultiplier(groupID int64, at time.Time) float64 {
	if s == nil || s.repo == nil || groupID <= 0 {
		return 1.0
	}
	now := time.Now().UTC()

	s.discountMu.RLock()
	fresh := !s.discountLoadedAt.IsZero() && now.Sub(s.discountLoadedAt) < activityDiscountCacheTTL
	rules := s.discountRules
	s.discountMu.RUnlock()

	if !fresh {
		s.refreshDiscountCache(context.Background(), now)
		s.discountMu.RLock()
		rules = s.discountRules
		s.discountMu.RUnlock()
	}
	return ResolveBestDiscountMultiplier(rules, groupID, at.UTC())
}

func (s *ActivityService) refreshDiscountCache(ctx context.Context, now time.Time) {
	s.discountMu.Lock()
	if s.discountLoading || (!s.discountLoadedAt.IsZero() && now.Sub(s.discountLoadedAt) < activityDiscountCacheTTL) {
		s.discountMu.Unlock()
		return
	}
	s.discountLoading = true
	s.discountMu.Unlock()

	defer func() {
		s.discountMu.Lock()
		s.discountLoading = false
		s.discountMu.Unlock()
	}()

	loadCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	rules, err := s.repo.ListActiveFlashDiscountRules(loadCtx, now)
	if err != nil {
		logger.LegacyPrintf("service.activity", "[Activity] Failed to refresh flash discount cache: %v", err)
		return
	}
	s.discountMu.Lock()
	s.discountRules = rules
	s.discountLoadedAt = now
	s.discountMu.Unlock()
}

func (s *ActivityService) validateGroupsExist(ctx context.Context, groupIDs []int64) error {
	if s.groupRepo == nil {
		return nil
	}
	for _, gid := range groupIDs {
		if _, err := s.groupRepo.GetByID(ctx, gid); err != nil {
			return infraerrors.BadRequest("INVALID_ACTIVITY_GROUP", fmt.Sprintf("group not found: %d", gid))
		}
	}
	return nil
}

// ListActivities 返回管理端活动列表。
func (s *ActivityService) ListActivities(ctx context.Context, filter ActivityListFilter) ([]Activity, error) {
	return s.repo.List(ctx, filter)
}

// GetActivity 返回单个活动详情。
func (s *ActivityService) GetActivity(ctx context.Context, id int64) (*Activity, error) {
	return s.repo.GetByID(ctx, id)
}

// CreateActivity 校验并创建新活动。
func (s *ActivityService) CreateActivity(ctx context.Context, in *ActivityWriteInput) (*Activity, error) {
	normalized, err := ValidateAndNormalizeActivityInput(in)
	if err != nil {
		return nil, err
	}
	if err := s.validateGroupsExist(ctx, normalized.GroupIDs); err != nil {
		return nil, err
	}
	var createdBy *int64
	if normalized.ActorID > 0 {
		v := normalized.ActorID
		createdBy = &v
	}
	act := &Activity{
		Name:        normalized.Name,
		Description: normalized.Description,
		Type:        normalized.Type,
		Status:      normalized.Status,
		GroupIDs:    normalized.GroupIDs,
		StartsAt:    normalized.StartsAt,
		EndsAt:      normalized.EndsAt,
		Config:      normalized.Config,
		CreatedBy:   createdBy,
	}
	if err := s.repo.Create(ctx, act); err != nil {
		return nil, err
	}
	s.invalidateDiscountCache()
	return act, nil
}

// UpdateActivity 更新活动；已结算或结算中的活动仅允许修改名称与描述，防止篡改已发奖规则。
func (s *ActivityService) UpdateActivity(ctx context.Context, id int64, in *ActivityWriteInput) (*Activity, error) {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing.Status == ActivityStatusSettled || existing.Status == ActivityStatusSettling {
		name := strings.TrimSpace(in.Name)
		if name == "" {
			return nil, infraerrors.BadRequest("INVALID_ACTIVITY", "activity name is required")
		}
		if len([]rune(name)) > 200 {
			return nil, infraerrors.BadRequest("INVALID_ACTIVITY", "activity name must be at most 200 characters")
		}
		existing.Name = name
		existing.Description = strings.TrimSpace(in.Description)
		if err := s.repo.Update(ctx, existing); err != nil {
			return nil, err
		}
		return existing, nil
	}

	normalized, err := ValidateAndNormalizeActivityInput(in)
	if err != nil {
		return nil, err
	}
	if err := s.validateGroupsExist(ctx, normalized.GroupIDs); err != nil {
		return nil, err
	}
	existing.Name = normalized.Name
	existing.Description = normalized.Description
	existing.Type = normalized.Type
	existing.Status = normalized.Status
	existing.GroupIDs = normalized.GroupIDs
	existing.StartsAt = normalized.StartsAt
	existing.EndsAt = normalized.EndsAt
	existing.Config = normalized.Config

	if err := s.repo.Update(ctx, existing); err != nil {
		return nil, err
	}
	s.invalidateDiscountCache()
	return existing, nil
}

// DeleteActivity 删除活动及其奖励明细。
func (s *ActivityService) DeleteActivity(ctx context.Context, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	s.invalidateDiscountCache()
	return nil
}

// ListActivityRewards 返回管理端奖励发放明细。
func (s *ActivityService) ListActivityRewards(ctx context.Context, activityID int64) ([]ActivityReward, error) {
	act, err := s.repo.GetByID(ctx, activityID)
	if err != nil {
		return nil, err
	}
	rewards, err := s.repo.ListRewardsByActivityID(ctx, activityID)
	if err != nil {
		return nil, err
	}
	if act.Type == ActivityTypeLottery && act.Config.LotteryMode == LotteryModeRandomPool {
		// 兼容历史已结算记录，保证拼手气结果始终按获得金额降序并重排名次。
		sort.SliceStable(rewards, func(i, j int) bool {
			return rewards[i].Amount > rewards[j].Amount
		})
		for i := range rewards {
			rewards[i].Rank = i + 1
		}
	}
	return rewards, nil
}

// ProcessDueActivities 扫描所有已到期且未结算的活动并逐一执行结算与发奖。
func (s *ActivityService) ProcessDueActivities(ctx context.Context) error {
	now := time.Now().UTC()
	due, err := s.repo.ListDueUnsettled(ctx, now)
	if err != nil {
		return err
	}
	for _, act := range due {
		if _, err := s.SettleActivity(ctx, act.ID, false); err != nil {
			logger.LegacyPrintf("service.activity", "[Activity] Failed to settle due activity (id=%d): %v", act.ID, err)
		}
	}
	return nil
}

// SettleActivity 对单个活动执行幂等抢占、中奖计算与余额发放。
// force 为 false 时仅允许结算已到期的活动。
func (s *ActivityService) SettleActivity(ctx context.Context, id int64, force bool) (*Activity, error) {
	act, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if act.Status == ActivityStatusSettled {
		return act, nil
	}
	if act.Status == ActivityStatusDisabled {
		return nil, infraerrors.BadRequest("ACTIVITY_DISABLED", "disabled activity cannot be settled")
	}
	now := time.Now().UTC()
	if !force && now.Before(act.EndsAt) {
		return nil, infraerrors.BadRequest("ACTIVITY_NOT_ENDED", "activity has not ended yet")
	}

	claimed, err := s.repo.ClaimForSettlement(ctx, id)
	if err != nil {
		return nil, err
	}
	if !claimed {
		return s.repo.GetByID(ctx, id)
	}

	summary := &ActivitySettlementSummary{}
	if act.Type == ActivityTypeLottery || act.Type == ActivityTypeUsageRanking {
		activeUsers, usageErr := s.repo.ListActiveUsersUsageByGroups(ctx, act.GroupIDs, act.StartsAt, act.EndsAt)
		if usageErr != nil {
			_ = s.repo.RevertSettlingToActive(ctx, id)
			return nil, usageErr
		}
		summary.ActiveUserCount = len(activeUsers)

		var calculated []ActivityReward
		if act.Type == ActivityTypeLottery {
			calculated = ComputeLotteryRewards(act.Config, activeUsers, cryptoRandFloat64, cryptoShuffleUsers)
		} else {
			calculated = ComputeUsageRankingRewards(act.Config, activeUsers)
		}
		for i := range calculated {
			calculated[i].ActivityID = act.ID
		}
		if err := s.repo.InsertRewardsIgnoreConflict(ctx, calculated); err != nil {
			_ = s.repo.RevertSettlingToActive(ctx, id)
			return nil, err
		}

		if err := s.payoutPendingRewards(ctx, act, summary); err != nil {
			_ = s.repo.RevertSettlingToActive(ctx, id)
			return nil, err
		}
	}

	settledAt := time.Now().UTC()
	if err := s.repo.MarkSettled(ctx, act.ID, settledAt, summary); err != nil {
		return nil, err
	}
	s.invalidateDiscountCache()
	return s.repo.GetByID(ctx, act.ID)
}

// RetryFailedRewards 重试指定活动中发放失败的奖励项并刷新结算摘要。
func (s *ActivityService) RetryFailedRewards(ctx context.Context, id int64) (*Activity, error) {
	act, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if act.Type == ActivityTypeFlashDiscount {
		return act, nil
	}
	summary := &ActivitySettlementSummary{}
	if act.SettlementSummary != nil {
		summary.ActiveUserCount = act.SettlementSummary.ActiveUserCount
	}
	if err := s.payoutPendingRewards(ctx, act, summary); err != nil {
		return nil, err
	}
	settledAt := time.Now().UTC()
	if act.SettledAt != nil {
		settledAt = *act.SettledAt
	}
	if err := s.repo.MarkSettled(ctx, act.ID, settledAt, summary); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, act.ID)
}

func (s *ActivityService) payoutPendingRewards(ctx context.Context, act *Activity, summary *ActivitySettlementSummary) error {
	rewards, err := s.repo.ListRewardsByActivityID(ctx, act.ID)
	if err != nil {
		return err
	}
	summary.WinnerCount = len(rewards)
	summary.PaidCount = 0
	summary.FailedCount = 0
	summary.TotalPaidAmount = 0

	for _, rw := range rewards {
		if rw.Status == ActivityRewardStatusPaid {
			summary.PaidCount++
			summary.TotalPaidAmount += rw.Amount
			continue
		}
		if err := s.userRepo.UpdateBalance(ctx, rw.UserID, rw.Amount); err != nil {
			_ = s.repo.MarkRewardFailed(ctx, rw.ID, err.Error())
			summary.FailedCount++
			logger.LegacyPrintf("service.activity", "[Activity] Failed to payout reward (activity_id=%d user_id=%d): %v", act.ID, rw.UserID, err)
			continue
		}
		now := time.Now().UTC()
		if err := s.repo.MarkRewardPaid(ctx, rw.ID, now); err != nil {
			logger.LegacyPrintf("service.activity", "[Activity] Balance credited but failed to mark paid (reward_id=%d): %v", rw.ID, err)
		}
		if s.billingCacheService != nil {
			_ = s.billingCacheService.InvalidateUserBalance(ctx, rw.UserID)
		}
		if s.redeemCodeRepo != nil {
			if code, codeErr := GenerateRedeemCode(); codeErr == nil {
				note := fmt.Sprintf("活动奖励: %s", act.Name)
				if strings.TrimSpace(rw.TierName) != "" {
					note = fmt.Sprintf("%s (%s)", note, rw.TierName)
				}
				userID := rw.UserID
				_ = s.redeemCodeRepo.Create(ctx, &RedeemCode{
					Code:   code,
					Type:   AdjustmentTypeAdminBalance,
					Value:  rw.Amount,
					Status: StatusUsed,
					UsedBy: &userID,
					UsedAt: &now,
					Notes:  note,
				})
			}
		}
		summary.PaidCount++
		summary.TotalPaidAmount += rw.Amount
	}
	summary.TotalPaidAmount = roundToCentsFloat(summary.TotalPaidAmount)
	return nil
}

func (s *ActivityService) buildUserVisibleGroups(ctx context.Context, userID int64) (map[int64]Group, error) {
	result := make(map[int64]Group)
	if s.groupRepo == nil || s.apiKeyService == nil {
		return result, nil
	}
	groups, err := s.groupRepo.ListActive(ctx)
	if err != nil {
		return nil, err
	}
	allowedGroups, restrictPublicGroups, err := s.apiKeyService.GetUserGroupVisibility(ctx, userID)
	if err != nil {
		return nil, err
	}
	for _, g := range groups {
		if g.IsExclusive || restrictPublicGroups {
			if _, ok := allowedGroups[g.ID]; !ok {
				continue
			}
		}
		result[g.ID] = g
	}
	return result, nil
}

func toPublicActivitySummary(act *Activity, visibleGroups map[int64]Group) (PublicActivitySummary, bool) {
	discountMap := make(map[int64]float64, len(act.Config.GroupDiscounts))
	for _, gd := range act.Config.GroupDiscounts {
		discountMap[gd.GroupID] = gd.Multiplier
	}

	matched := make([]ActivityGroupBrief, 0)
	for _, gid := range act.GroupIDs {
		g, ok := visibleGroups[gid]
		if !ok {
			continue
		}
		brief := ActivityGroupBrief{
			ID:       g.ID,
			Name:     g.Name,
			Platform: g.Platform,
		}
		if mult, has := discountMap[gid]; has {
			m := mult
			brief.Multiplier = &m
		}
		matched = append(matched, brief)
	}
	if len(matched) == 0 {
		return PublicActivitySummary{}, false
	}

	// 仅保留当前用户可见分组的折扣项，避免泄露未授权分组信息。
	publicCfg := ActivityConfig{
		LotteryMode: act.Config.LotteryMode,
		WinnerCount: act.Config.WinnerCount,
		TotalAmount: act.Config.TotalAmount,
		FixedAmount: act.Config.FixedAmount,
		PrizeTiers:  act.Config.PrizeTiers,
	}
	if act.Type == ActivityTypeFlashDiscount {
		filteredDiscounts := make([]ActivityGroupDiscount, 0, len(matched))
		for _, g := range matched {
			if g.Multiplier != nil {
				filteredDiscounts = append(filteredDiscounts, ActivityGroupDiscount{
					GroupID:    g.ID,
					Multiplier: *g.Multiplier,
				})
			}
		}
		publicCfg.GroupDiscounts = filteredDiscounts
	}

	return PublicActivitySummary{
		ID:          act.ID,
		Name:        act.Name,
		Description: act.Description,
		Type:        act.Type,
		Status:      act.Status,
		StartsAt:    act.StartsAt,
		EndsAt:      act.EndsAt,
		Config:      publicCfg,
		Groups:      matched,
		Settled:     act.Status == ActivityStatusSettled,
	}, true
}

func (s *ActivityService) buildVisibleGroupsForRole(ctx context.Context, userID int64, isAdmin bool) (map[int64]Group, error) {
	if !isAdmin {
		return s.buildUserVisibleGroups(ctx, userID)
	}
	result := make(map[int64]Group)
	if s.groupRepo == nil {
		return result, nil
	}
	groups, err := s.groupRepo.ListActive(ctx)
	if err != nil {
		return nil, err
	}
	for _, g := range groups {
		result[g.ID] = g
	}
	return result, nil
}

func (s *ActivityService) loadActivityParticipation(
	ctx context.Context,
	act *Activity,
	currentUserID int64,
	isAdmin bool,
	now time.Time,
) (*PublicActivityParticipation, error) {
	if now.Before(act.StartsAt) {
		out := &PublicActivityParticipation{
			Participants: []PublicActivityParticipant{},
		}
		if isAdmin {
			zero := 0.0
			out.TotalUsageCost = &zero
		}
		return out, nil
	}
	windowEnd := now
	if !now.Before(act.EndsAt) {
		windowEnd = act.EndsAt
	}
	activeUsers, err := s.repo.ListActiveUsersUsageByGroups(ctx, act.GroupIDs, act.StartsAt, windowEnd)
	if err != nil {
		return nil, err
	}
	return BuildActivityParticipation(act.Type, activeUsers, currentUserID, isAdmin, activityDetailParticipantLimit), nil
}

// GetAdminActivityParticipation 返回管理端指定活动（含停用）的参与情况与具体用量明细。
func (s *ActivityService) GetAdminActivityParticipation(ctx context.Context, activityID, actorUserID int64) (*PublicActivityParticipation, error) {
	act, err := s.repo.GetByID(ctx, activityID)
	if err != nil {
		return nil, err
	}
	return s.loadActivityParticipation(ctx, act, actorUserID, true, time.Now().UTC())
}

// ListVisibleActivitiesForUser 返回当前用户可访问任一选定分组的活动列表（OR 规则）；管理员可查看全部非停用活动。
func (s *ActivityService) ListVisibleActivitiesForUser(ctx context.Context, userID int64, isAdmin bool) ([]PublicActivitySummary, error) {
	visibleGroups, err := s.buildVisibleGroupsForRole(ctx, userID, isAdmin)
	if err != nil {
		return nil, err
	}
	if len(visibleGroups) == 0 {
		return []PublicActivitySummary{}, nil
	}
	candidates, err := s.repo.ListVisibleCandidates(ctx)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	out := make([]PublicActivitySummary, 0, len(candidates))
	for i := range candidates {
		if summary, ok := toPublicActivitySummary(&candidates[i], visibleGroups); ok {
			out = append(out, summary)
		}
	}

	// 按进行中 -> 即将开始 -> 已结束排序，同状态按开始时间倒序。
	phaseOrder := func(a PublicActivitySummary) int {
		if !now.Before(a.StartsAt) && now.Before(a.EndsAt) && !a.Settled {
			return 0
		}
		if now.Before(a.StartsAt) && !a.Settled {
			return 1
		}
		return 2
	}
	sort.SliceStable(out, func(i, j int) bool {
		pi, pj := phaseOrder(out[i]), phaseOrder(out[j])
		if pi != pj {
			return pi < pj
		}
		return out[i].StartsAt.After(out[j].StartsAt)
	})
	return out, nil
}

// GetVisibleActivityDetailForUser 返回单个可见活动详情，包含脱敏参与情况（用量排名含实时排名）；
// 管理员额外可见具体用量数据，活动结束后附带仅含头像与用户名的获奖名单。
func (s *ActivityService) GetVisibleActivityDetailForUser(ctx context.Context, userID, activityID int64, isAdmin bool) (*PublicActivityDetail, error) {
	visibleGroups, err := s.buildVisibleGroupsForRole(ctx, userID, isAdmin)
	if err != nil {
		return nil, err
	}
	act, err := s.repo.GetByID(ctx, activityID)
	if err != nil {
		return nil, err
	}
	if act.Status == ActivityStatusDisabled {
		return nil, ErrActivityNotFound
	}
	summary, ok := toPublicActivitySummary(act, visibleGroups)
	if !ok {
		return nil, ErrActivityNotFound
	}

	now := time.Now().UTC()
	participation, partErr := s.loadActivityParticipation(ctx, act, userID, isAdmin, now)
	if partErr != nil {
		return nil, partErr
	}

	winners := make([]PublicActivityWinner, 0)
	if (act.Status == ActivityStatusSettled || !now.Before(act.EndsAt)) &&
		(act.Type == ActivityTypeLottery || act.Type == ActivityTypeUsageRanking) {
		rewards, rewardErr := s.repo.ListRewardsByActivityID(ctx, act.ID)
		if rewardErr != nil {
			return nil, rewardErr
		}
		if act.Type == ActivityTypeLottery && act.Config.LotteryMode == LotteryModeRandomPool {
			// 兼容历史已结算记录，保证拼手气获奖名单按获得金额降序并重排名次。
			sort.SliceStable(rewards, func(i, j int) bool {
				return rewards[i].Amount > rewards[j].Amount
			})
			for i := range rewards {
				rewards[i].Rank = i + 1
			}
		}
		for _, rw := range rewards {
			winners = append(winners, PublicActivityWinner{
				Username:  formatActivityDisplayName(rw.Username, rw.UserID),
				AvatarURL: rw.AvatarURL,
				Rank:      rw.Rank,
				TierName:  rw.TierName,
				Amount:    rw.Amount,
			})
		}
	}

	return &PublicActivityDetail{
		PublicActivitySummary: summary,
		Winners:               winners,
		Participation:         participation,
	}, nil
}
