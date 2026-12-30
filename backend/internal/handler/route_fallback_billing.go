package handler

import (
	"context"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// resolveRouteFallbackBilling 在多分组路由（CandidateGroupIDs）降级到低优先级分组时，
// 返回指向实际执行分组的计费 APIKey 与对应渠道映射。
//
// 对于未发生多分组降级、或仅发生 ClaudeCodeOnly 跨组降级（RouteGroupFallback=false）的请求，
// 原样返回 baseAPIKey 与 baseMapping，保持既有计费归属语义不变。
func resolveRouteFallbackBilling(
	ctx context.Context,
	baseAPIKey *service.APIKey,
	baseMapping service.ChannelMappingResult,
	selection *service.AccountSelectionResult,
	reqModel string,
	resolveMapping func(ctx context.Context, groupID *int64, model string) (service.ChannelMappingResult, bool),
) (*service.APIKey, service.ChannelMappingResult, bool) {
	if baseAPIKey == nil || selection == nil || !selection.RouteGroupFallback || selection.EffectiveGroup == nil {
		return baseAPIKey, baseMapping, false
	}
	if selection.EffectiveGroup.ID == derefGroupID(baseAPIKey.GroupID) {
		return baseAPIKey, baseMapping, false
	}
	billingKey := cloneAPIKeyWithGroup(baseAPIKey, selection.EffectiveGroup)
	billingMapping := baseMapping
	if resolveMapping != nil && strings.TrimSpace(reqModel) != "" {
		resolved, _ := resolveMapping(ctx, billingKey.GroupID, reqModel)
		billingMapping = resolved
	}
	return billingKey, billingMapping, true
}
