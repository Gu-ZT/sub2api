package service

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

// InvitationUserPreset 定义生成邀请码时可提前配置的用户属性与分组规则。
// 所有字段均为可选：为 nil 或空时表示不覆盖对应注册默认值。
type InvitationUserPreset struct {
	Username             *string            `json:"username,omitempty"`
	Role                 *string            `json:"role,omitempty"`
	Notes                *string            `json:"notes,omitempty"`
	Concurrency          *int               `json:"concurrency,omitempty"`
	RPMLimit             *int               `json:"rpm_limit,omitempty"`
	CustomAttributes     map[int64]string   `json:"custom_attributes,omitempty"`
	AllowedGroups        []int64            `json:"allowed_groups,omitempty"`
	RestrictPublicGroups *bool              `json:"restrict_public_groups,omitempty"`
	GroupRates           map[int64]*float64 `json:"group_rates,omitempty"`
}

// InvitationPresetRepository 持久化与读取邀请码关联的用户预设配置。
type InvitationPresetRepository interface {
	SaveBatch(ctx context.Context, redeemCodeIDs []int64, preset *InvitationUserPreset) error
	GetByRedeemCodeID(ctx context.Context, redeemCodeID int64) (*InvitationUserPreset, error)
	GetByRedeemCodeIDs(ctx context.Context, redeemCodeIDs []int64) (map[int64]*InvitationUserPreset, error)
}

// IsEmpty 判断预设中是否没有任何需要生效的字段。
func (p *InvitationUserPreset) IsEmpty() bool {
	if p == nil {
		return true
	}
	if p.Username != nil && strings.TrimSpace(*p.Username) != "" {
		return false
	}
	if p.Role != nil && strings.TrimSpace(*p.Role) != "" {
		return false
	}
	if p.Notes != nil && strings.TrimSpace(*p.Notes) != "" {
		return false
	}
	if p.Concurrency != nil || p.RPMLimit != nil {
		return false
	}
	if len(p.CustomAttributes) > 0 || len(p.AllowedGroups) > 0 || len(p.GroupRates) > 0 {
		return false
	}
	if p.RestrictPublicGroups != nil && *p.RestrictPublicGroups {
		return false
	}
	return true
}

// IsAdminRole 判断预设是否会将注册用户设为管理员。
func (p *InvitationUserPreset) IsAdminRole() bool {
	return p != nil && p.Role != nil && strings.TrimSpace(*p.Role) == RoleAdmin
}

// ToAttributeInputs 将自定义属性映射按属性 ID 升序转换为写入切片，便于确定性校验与批量写入。
func (p *InvitationUserPreset) ToAttributeInputs() []UpdateUserAttributeInput {
	if p == nil || len(p.CustomAttributes) == 0 {
		return nil
	}
	ids := make([]int64, 0, len(p.CustomAttributes))
	for id := range p.CustomAttributes {
		if id > 0 {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool {
		return ids[i] < ids[j]
	})
	out := make([]UpdateUserAttributeInput, 0, len(ids))
	for _, id := range ids {
		out = append(out, UpdateUserAttributeInput{
			AttributeID: id,
			Value:       p.CustomAttributes[id],
		})
	}
	return out
}

// NormalizeAndValidate 清洗并校验邀请码用户预设。
// 返回 (nil, nil) 表示没有需要保存的有效预设字段。
func (p *InvitationUserPreset) NormalizeAndValidate() (*InvitationUserPreset, error) {
	if p == nil {
		return nil, nil
	}
	out := &InvitationUserPreset{}

	if p.Username != nil {
		trimmed := strings.TrimSpace(*p.Username)
		if trimmed != "" {
			if len([]rune(trimmed)) > 100 {
				return nil, infraerrors.BadRequest("INVALID_INVITATION_PRESET", "username must be at most 100 characters")
			}
			out.Username = &trimmed
		}
	}

	if p.Role != nil {
		trimmed := strings.TrimSpace(*p.Role)
		if trimmed != "" {
			normalizedRole, err := normalizeUserRole(trimmed, RoleUser)
			if err != nil {
				return nil, err
			}
			out.Role = &normalizedRole
		}
	}

	if p.Notes != nil && strings.TrimSpace(*p.Notes) != "" {
		notes := *p.Notes
		out.Notes = &notes
	}

	if p.Concurrency != nil {
		if *p.Concurrency < 0 {
			return nil, infraerrors.BadRequest("INVALID_INVITATION_PRESET", "concurrency must be >= 0")
		}
		v := *p.Concurrency
		out.Concurrency = &v
	}

	if p.RPMLimit != nil {
		if *p.RPMLimit < 0 {
			return nil, infraerrors.BadRequest("INVALID_INVITATION_PRESET", "rpm_limit must be >= 0")
		}
		v := *p.RPMLimit
		out.RPMLimit = &v
	}

	if len(p.AllowedGroups) > 0 {
		seen := make(map[int64]struct{}, len(p.AllowedGroups))
		groups := make([]int64, 0, len(p.AllowedGroups))
		for _, gid := range p.AllowedGroups {
			if gid <= 0 {
				continue
			}
			if _, ok := seen[gid]; ok {
				continue
			}
			seen[gid] = struct{}{}
			groups = append(groups, gid)
		}
		if len(groups) > 0 {
			out.AllowedGroups = groups
		}
	}

	// 默认不限制公开分组，仅在显式开启时持久化。
	if p.RestrictPublicGroups != nil && *p.RestrictPublicGroups {
		restrict := true
		out.RestrictPublicGroups = &restrict
	}

	if len(p.GroupRates) > 0 {
		rates := make(map[int64]*float64, len(p.GroupRates))
		for groupID, rate := range p.GroupRates {
			if groupID <= 0 || rate == nil {
				continue
			}
			if *rate <= 0 {
				return nil, infraerrors.BadRequest("INVALID_INVITATION_PRESET", fmt.Sprintf("rate_multiplier must be > 0 (group_id=%d)", groupID))
			}
			r := *rate
			rates[groupID] = &r
		}
		if len(rates) > 0 {
			out.GroupRates = rates
		}
	}

	if len(p.CustomAttributes) > 0 {
		attrs := make(map[int64]string, len(p.CustomAttributes))
		for attrID, val := range p.CustomAttributes {
			if attrID <= 0 {
				continue
			}
			if isBlankPresetAttributeValue(val) {
				continue
			}
			attrs[attrID] = val
		}
		if len(attrs) > 0 {
			out.CustomAttributes = attrs
		}
	}

	if out.IsEmpty() {
		return nil, nil
	}
	return out, nil
}

func isBlankPresetAttributeValue(val string) bool {
	trimmed := strings.TrimSpace(val)
	if trimmed == "" {
		return true
	}
	if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
		var items []string
		if err := json.Unmarshal([]byte(trimmed), &items); err == nil && len(items) == 0 {
			return true
		}
	}
	return false
}

// SetInvitationPresetDeps 注入邀请码预设加载与应用所需的依赖。
// 采用 setter 方式保持 NewAuthService 公开构造签名兼容既有调用方。
func (s *AuthService) SetInvitationPresetDeps(
	presetRepo InvitationPresetRepository,
	userGroupRateRepo UserGroupRateRepository,
	userAttributeService *UserAttributeService,
) {
	if s == nil {
		return
	}
	s.invitationPresetRepo = presetRepo
	s.userGroupRateRepo = userGroupRateRepo
	s.userAttributeService = userAttributeService
}

func (s *AuthService) loadInvitationPreset(ctx context.Context, invitation *RedeemCode) *InvitationUserPreset {
	if s == nil || invitation == nil || invitation.ID <= 0 || s.invitationPresetRepo == nil {
		return nil
	}
	preset, err := s.invitationPresetRepo.GetByRedeemCodeID(ctx, invitation.ID)
	if err != nil {
		// 预设读取失败不阻断正常注册流程，仅记录日志便于排查。
		logger.LegacyPrintf("service.auth", "[Auth] Failed to load invitation preset (code_id=%d): %v", invitation.ID, err)
		return nil
	}
	return preset
}

func (s *AuthService) applyInvitationPresetBeforeUserCreate(ctx context.Context, user *User, invitation *RedeemCode) *InvitationUserPreset {
	if user == nil || invitation == nil {
		return nil
	}
	preset := s.loadInvitationPreset(ctx, invitation)
	if preset == nil {
		return nil
	}
	if preset.Username != nil {
		trimmed := strings.TrimSpace(*preset.Username)
		if trimmed != "" {
			user.Username = trimmed
		}
	}
	if preset.Role != nil {
		if role, err := normalizeUserRole(*preset.Role, user.Role); err == nil {
			user.Role = role
		} else {
			logger.LegacyPrintf("service.auth", "[Auth] Ignored invalid invitation preset role (code_id=%d): %v", invitation.ID, err)
		}
	}
	if preset.Notes != nil {
		user.Notes = *preset.Notes
	}
	if preset.Concurrency != nil {
		user.Concurrency = *preset.Concurrency
	}
	if preset.RPMLimit != nil {
		user.RPMLimit = *preset.RPMLimit
	}
	if len(preset.AllowedGroups) > 0 {
		user.AllowedGroups = append([]int64(nil), preset.AllowedGroups...)
	}
	if preset.RestrictPublicGroups != nil {
		user.RestrictPublicGroups = *preset.RestrictPublicGroups
	}
	return preset
}

func (s *AuthService) applyInvitationPresetAfterUserCreate(ctx context.Context, user *User, preset *InvitationUserPreset) {
	if s == nil || user == nil || user.ID <= 0 || preset == nil {
		return
	}
	if len(preset.GroupRates) > 0 && s.userGroupRateRepo != nil {
		if err := s.userGroupRateRepo.SyncUserGroupRates(ctx, user.ID, preset.GroupRates); err != nil {
			logger.LegacyPrintf("service.auth", "[Auth] Failed to apply invitation preset group rates (user_id=%d): %v", user.ID, err)
		}
	}
	if len(preset.CustomAttributes) > 0 && s.userAttributeService != nil {
		if err := s.userAttributeService.ApplyPresetUserAttributes(ctx, user.ID, preset.ToAttributeInputs()); err != nil {
			logger.LegacyPrintf("service.auth", "[Auth] Failed to apply invitation preset custom attributes (user_id=%d): %v", user.ID, err)
		}
	}
}
