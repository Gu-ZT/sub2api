package service

// API Key 多分组路由（Multi-Group Routing）。
//
// 需求：API Key 可绑定多个分组并设置优先级。请求路由规则：
//  1. 优先级高的分组优先使用（数字小的 priority 优先级高）；
//  2. 高优先级分组不可用（分组非激活 / 组内无可用账号）时，降级到下一优先级分组；
//  3. 同一优先级内存在多个分组时，按会话 ID 决定分组，且相同会话 ID 尽量稳定
//     落在同一分组（会话粘性）；
//  4. 密钥列表展示时只显示优先级最高分组中的第一个分组。
//
// 本文件只包含与存储无关的纯选择逻辑，便于独立单测；存储与认证接入
// 见 api_key_service.go / api_key_auth_cache_impl.go。

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"sort"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
)

// APIKeyGroupRoute 表示 API Key 的一条分组路由。
type APIKeyGroupRoute struct {
	GroupID  int64 `json:"group_id"` // 分组 ID
	Priority int   `json:"priority"` // 优先级：数字越小优先级越高（1 最高）
}

// SortAPIKeyGroupRoutes 按优先级升序（高优先级在前）稳定排序；同优先级按 GroupID 升序。
func SortAPIKeyGroupRoutes(routes []APIKeyGroupRoute) []APIKeyGroupRoute {
	sorted := make([]APIKeyGroupRoute, len(routes))
	copy(sorted, routes)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Priority != sorted[j].Priority {
			return sorted[i].Priority < sorted[j].Priority
		}
		return sorted[i].GroupID < sorted[j].GroupID
	})
	return sorted
}

// FirstAPIKeyGroupRoute 返回优先级最高的分组路由（用于密钥列表展示）。
// 空路由返回 ok=false。
func FirstAPIKeyGroupRoute(routes []APIKeyGroupRoute) (APIKeyGroupRoute, bool) {
	if len(routes) == 0 {
		return APIKeyGroupRoute{}, false
	}
	sorted := SortAPIKeyGroupRoutes(routes)
	// 同优先级中取 GroupID 最小的"第一个"分组。
	first := sorted[0]
	for _, r := range sorted {
		if r.Priority == first.Priority && r.GroupID < first.GroupID {
			first = r
		}
	}
	return first, true
}

// groupAvailability 报告某分组是否可用（active 且有可用账号）。
// 由调用方注入真实实现，便于纯逻辑单测。
type groupAvailability func(groupID int64) bool

// SelectGroupForSession 在多分组路由中为当前会话选择应使用的分组。
//
// 参数：
//   - routes：该 API Key 的分组路由（未排序亦可，内部会排序）。
//   - sessionID：客户端会话标识（x-session-id），可为空。
//   - available：分组可用性判定。nil 时视为所有分组可用。
//
// 规则：
//   - 按优先级从高到低遍历；若某优先级内存在可用分组，则在该优先级内选择，不再降级。
//   - 同一优先级内：若存在会话 ID，按 hash(sessionID+groupID) 稳定选择——同一会话
//     每次都落在同一分组（在分组数量不变时）；无会话 ID 时按 GroupID 升序取第一个可用。
//   - 所有分组都不可用时返回 0（表示无可用分组，调用方走无可用账号错误路径）。
func SelectGroupForSession(routes []APIKeyGroupRoute, sessionID string, available groupAvailability) int64 {
	if len(routes) == 0 {
		return 0
	}
	sorted := SortAPIKeyGroupRoutes(routes)
	if available == nil {
		available = func(int64) bool { return true }
	}

	for i := 0; i < len(sorted); {
		// 收集同一优先级的分组。
		priority := sorted[i].Priority
		tier := make([]APIKeyGroupRoute, 0, 4)
		for i < len(sorted) && sorted[i].Priority == priority {
			tier = append(tier, sorted[i])
			i++
		}
		if selected := selectAvailableInTier(tier, sessionID, available); selected != 0 {
			return selected
		}
		// 该优先级内没有可用分组 → 降级到下一优先级。
	}
	return 0
}

// selectAvailableInTier 在同一优先级分组内按会话粘性选择可用分组。
func selectAvailableInTier(tier []APIKeyGroupRoute, sessionID string, available groupAvailability) int64 {
	// 先筛出可用分组。
	usable := make([]APIKeyGroupRoute, 0, len(tier))
	for _, r := range tier {
		if available(r.GroupID) {
			usable = append(usable, r)
		}
	}
	if len(usable) == 0 {
		return 0
	}
	if sessionID == "" || len(usable) == 1 {
		// 无会话 ID 或仅一个可用分组：取 GroupID 最小者，行为稳定。
		sort.SliceStable(usable, func(i, j int) bool { return usable[i].GroupID < usable[j].GroupID })
		return usable[0].GroupID
	}
	// 会话粘性：hash(sessionID+groupID) 决定选择，同一会话稳定在同一分组。
	best := usable[0]
	bestScore := sessionGroupScore(sessionID, best.GroupID)
	for _, r := range usable[1:] {
		score := sessionGroupScore(sessionID, r.GroupID)
		if score > bestScore {
			best, bestScore = r, score
		}
	}
	return best.GroupID
}

// sessionGroupScore 计算会话-分组稳定得分（64 位无符号，值越大越优先）。
// 使用 SHA-256 取前 8 字节，同一 (sessionID, groupID) 恒定。
func sessionGroupScore(sessionID string, groupID int64) uint64 {
	h := sha256.New()
	_, _ = h.Write([]byte(sessionID))
	var gidBuf [8]byte
	binary.BigEndian.PutUint64(gidBuf[:], uint64(groupID))
	_, _ = h.Write(gidBuf[:])
	sum := h.Sum(nil)
	return binary.BigEndian.Uint64(sum[:8])
}

// routeCandidateIDs 返回按优先级升序（高优先级在前）的有序候选分组 ID 序列，
// 用于网关在首选分组无可用账号时降级遍历。同优先级内按 GroupID 升序保证确定性。
func routeCandidateIDs(routes []APIKeyGroupRoute) []int64 {
	sorted := SortAPIKeyGroupRoutes(routes)
	ids := make([]int64, 0, len(sorted))
	seen := make(map[int64]struct{}, len(sorted))
	for _, r := range sorted {
		if _, ok := seen[r.GroupID]; ok {
			continue
		}
		seen[r.GroupID] = struct{}{}
		ids = append(ids, r.GroupID)
	}
	return ids
}

// selectWithGroupRouteFallback 从当前分组开始遍历候选分组。
// 仅账号不可用错误会触发降级，其它错误立即返回。
func selectWithGroupRouteFallback[T any](candidates []int64, current int64, selectOne func(groupID int64) (T, error)) (T, error) {
	var zero T
	order := make([]int64, 0, len(candidates)+1)
	if current > 0 {
		order = append(order, current)
	}
	order = append(order, candidates...)

	var lastErr error
	seen := make(map[int64]struct{}, len(order))
	for _, groupID := range order {
		if groupID <= 0 {
			continue
		}
		if _, ok := seen[groupID]; ok {
			continue
		}
		seen[groupID] = struct{}{}
		result, err := selectOne(groupID)
		if err == nil {
			return result, nil
		}
		lastErr = err
		if !errors.Is(err, ErrNoAvailableAccounts) && !errors.Is(err, ErrNoAvailableCompactAccounts) {
			return zero, err
		}
	}
	if lastErr != nil {
		return zero, lastErr
	}
	return zero, ErrNoAvailableAccounts
}

// ResolveAPIKeyRoutingGroup 为 API Key 的多分组路由解析本次请求应使用的分组。
// 返回：
//   - groupID：选中的分组 ID（0 表示解析失败/无可用分组）
//   - group：选中的分组（尽力加载完整对象，可能为 nil）
//   - candidates：按优先级升序的有序候选分组 ID（供网关降级遍历）
//
// 规则：高优先级分组优先；高优先级分组不可用（删除/停用）时降级到下一优先级；
// 同一优先级内按会话 ID 稳定选择（会话粘性）。
// 当 API Key 未配置多分组路由（GroupRoutes 为空）时，直接返回原单分组。
func (s *APIKeyService) ResolveAPIKeyRoutingGroup(ctx context.Context, apiKey *APIKey, sessionID string) (int64, *Group, []int64, error) {
	gid, group, candidates, _, err := s.ResolveAPIKeyRoutingGroupForModels(ctx, apiKey, sessionID, nil)
	return gid, group, candidates, err
}

// candidateGroupFromContext 从上下文中读取多分组路由预加载的候选分组对象。
func candidateGroupFromContext(ctx context.Context, groupID int64) *Group {
	if ctx == nil || groupID <= 0 {
		return nil
	}
	groups, ok := ctx.Value(ctxkey.CandidateGroups).(map[int64]*Group)
	if !ok || len(groups) == 0 {
		return nil
	}
	return groups[groupID]
}

// ResolveAPIKeyRoutingGroupForModels 在多分组路由解析时同时检查目标模型是否由高优先级分组提供：
//   - 分组必须处于激活状态（非 deleted 且 active）；
//   - 若请求携带模型名：
//     1. 分组开启 ModelAllowlist 时，所有候选模型名必须全部被白名单允许；
//     2. 非 composite 单平台分组且已注入 accountRepo 时，组内至少存在一个可调度账号支持所请求的模型。
//
// 高优先级分组不提供目标模型时直接降级到下一优先级分组；
// 若所有分组都不提供目标模型，则回退到「仅按分组激活状态」的最高优先级分组，
// 以便后续中间件/handler 按既有协议返回 404 model_not_found。
func (s *APIKeyService) ResolveAPIKeyRoutingGroupForModels(ctx context.Context, apiKey *APIKey, sessionID string, requestedModels []string) (int64, *Group, []int64, map[int64]*Group, error) {
	if apiKey == nil || len(apiKey.GroupRoutes) == 0 {
		if apiKey == nil {
			return 0, nil, nil, nil, nil
		}
		var candidates []int64
		if apiKey.GroupID != nil && *apiKey.GroupID > 0 {
			candidates = []int64{*apiKey.GroupID}
		}
		return derefGroupID(apiKey.GroupID), apiKey.Group, candidates, nil, nil
	}

	// 清洗请求模型列表。
	models := make([]string, 0, len(requestedModels))
	for _, m := range requestedModels {
		if trimmed := strings.TrimSpace(m); trimmed != "" {
			models = append(models, trimmed)
		}
	}

	// 缓存单次请求内已加载的分组对象，避免对同一 groupID 重复查询数据库。
	groupCache := make(map[int64]*Group, len(apiKey.GroupRoutes))
	loadGroup := func(groupID int64) *Group {
		if g, ok := groupCache[groupID]; ok {
			return g
		}
		g, err := s.groupRepo.GetByIDLite(ctx, groupID)
		if err != nil || g == nil {
			groupCache[groupID] = nil
			return nil
		}
		groupCache[groupID] = g
		return g
	}

	isGroupActive := func(groupID int64) bool {
		g := loadGroup(groupID)
		if g == nil || strings.EqualFold(g.Status, "deleted") {
			return false
		}
		return g.IsActive()
	}

	modelSupportedCache := make(map[int64]bool, len(apiKey.GroupRoutes))
	isGroupAvailableForModels := func(groupID int64) bool {
		if cached, ok := modelSupportedCache[groupID]; ok {
			return cached
		}
		if !isGroupActive(groupID) {
			modelSupportedCache[groupID] = false
			return false
		}
		if len(models) == 0 {
			modelSupportedCache[groupID] = true
			return true
		}
		g := loadGroup(groupID)
		if g.ModelAllowlistEnabled() {
			for _, m := range models {
				if !g.ModelAllowlist.Allows(m) {
					modelSupportedCache[groupID] = false
					return false
				}
			}
		}
		if s.accountRepo != nil && g.Platform != "" && g.Platform != PlatformComposite {
			useMixed := g.Platform == PlatformAnthropic || g.Platform == PlatformGemini
			platforms := []string{g.Platform}
			if useMixed {
				platforms = append(platforms, PlatformAntigravity)
			}
			gid := g.ID
			accounts, err := s.accountRepo.ListModelAvailabilityCandidates(ctx, &gid, platforms, false)
			if err == nil {
				supported := false
				for i := range accounts {
					acc := &accounts[i]
					if useMixed && acc.Platform == PlatformAntigravity && !acc.IsMixedSchedulingEnabled() {
						continue
					}
					allMatched := true
					for _, m := range models {
						if !acc.IsModelSupported(m) {
							allMatched = false
							break
						}
					}
					if allMatched {
						supported = true
						break
					}
				}
				if !supported {
					modelSupportedCache[groupID] = false
					return false
				}
			}
		}
		modelSupportedCache[groupID] = true
		return true
	}

	allCandidates := routeCandidateIDs(apiKey.GroupRoutes)
	selected := SelectGroupForSession(apiKey.GroupRoutes, sessionID, isGroupAvailableForModels)
	candidates := allCandidates
	if len(models) > 0 && selected > 0 {
		filtered := make([]int64, 0, len(allCandidates))
		for _, cid := range allCandidates {
			if isGroupAvailableForModels(cid) {
				filtered = append(filtered, cid)
			}
		}
		if len(filtered) > 0 {
			candidates = filtered
		}
	}

	// 若带有模型筛选时没有任何分组满足模型支持，则退回仅按激活状态选择，
	// 保证下游中间件/handler 仍可返回标准的 404 model_not_found。
	if selected == 0 && len(models) > 0 {
		selected = SelectGroupForSession(apiKey.GroupRoutes, sessionID, isGroupActive)
	}
	if selected == 0 {
		// 所有路由分组均不可用：退回原单分组（若存在）以保持现有行为。
		if apiKey.GroupID != nil && *apiKey.GroupID > 0 {
			return *apiKey.GroupID, apiKey.Group, candidates, groupCache, nil
		}
		return 0, nil, candidates, groupCache, nil
	}

	// 确保候选分组都在 groupCache 中可用（SelectGroupForSession 在高优先级命中时不会加载低优先级分组）。
	for _, cid := range candidates {
		_ = loadGroup(cid)
	}

	var group *Group
	if g, err := s.groupRepo.GetByID(ctx, selected); err == nil {
		group = g
		groupCache[selected] = g
	} else if cached := loadGroup(selected); cached != nil {
		group = cached
	}
	return selected, group, candidates, groupCache, nil
}
