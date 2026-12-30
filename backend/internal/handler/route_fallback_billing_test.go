package handler

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

func TestResolveRouteFallbackBilling_UsesFallbackGroupAndReResolvesChannel(t *testing.T) {
	highGroupID := int64(10)
	highGroup := &service.Group{
		ID:             highGroupID,
		Name:           "High Priority",
		Platform:       service.PlatformOpenAI,
		RateMultiplier: 2.0,
	}
	lowGroup := &service.Group{
		ID:             20,
		Name:           "Low Priority",
		Platform:       service.PlatformOpenAI,
		RateMultiplier: 0.5,
	}
	baseKey := &service.APIKey{
		ID:      1,
		GroupID: &highGroupID,
		Group:   highGroup,
	}
	baseMapping := service.ChannelMappingResult{
		MappedModel: "gpt-5",
		ChannelID:   100,
	}
	selection := &service.AccountSelectionResult{
		EffectiveGroup:     lowGroup,
		EffectiveGroupID:   lowGroup.ID,
		RouteGroupFallback: true,
	}

	var resolvedForGroup int64
	billingKey, billingMapping, switched := resolveRouteFallbackBilling(
		context.Background(),
		baseKey,
		baseMapping,
		selection,
		"gpt-5",
		func(_ context.Context, groupID *int64, model string) (service.ChannelMappingResult, bool) {
			if groupID != nil {
				resolvedForGroup = *groupID
			}
			return service.ChannelMappingResult{
				MappedModel: model,
				ChannelID:   200,
			}, false
		},
	)

	if !switched {
		t.Fatalf("expected switched=true for multi-group route fallback")
	}
	if billingKey == baseKey {
		t.Fatalf("expected cloned billingKey, got same pointer")
	}
	if billingKey.GroupID == nil || *billingKey.GroupID != lowGroup.ID {
		t.Fatalf("billingKey.GroupID = %v, want %d", billingKey.GroupID, lowGroup.ID)
	}
	if billingKey.Group == nil || billingKey.Group.RateMultiplier != 0.5 {
		t.Fatalf("billingKey.Group.RateMultiplier = %v, want 0.5", billingKey.Group)
	}
	if baseKey.GroupID == nil || *baseKey.GroupID != highGroupID || baseKey.Group.RateMultiplier != 2.0 {
		t.Fatalf("baseKey must not be mutated")
	}
	if resolvedForGroup != lowGroup.ID {
		t.Fatalf("resolveMapping called with group %d, want %d", resolvedForGroup, lowGroup.ID)
	}
	if billingMapping.ChannelID != 200 {
		t.Fatalf("billingMapping.ChannelID = %d, want 200", billingMapping.ChannelID)
	}
}

func TestResolveRouteFallbackBilling_PreservesBaseKeyForNonRouteFallback(t *testing.T) {
	highGroupID := int64(10)
	highGroup := &service.Group{
		ID:             highGroupID,
		RateMultiplier: 2.0,
	}
	fallbackGroup := &service.Group{
		ID:             20,
		RateMultiplier: 0.5,
	}
	baseKey := &service.APIKey{
		ID:      1,
		GroupID: &highGroupID,
		Group:   highGroup,
	}
	baseMapping := service.ChannelMappingResult{
		MappedModel: "claude-sonnet-4-5",
		ChannelID:   100,
	}
	// ClaudeCodeOnly fallback sets EffectiveGroup but leaves RouteGroupFallback=false.
	selection := &service.AccountSelectionResult{
		EffectiveGroup:     fallbackGroup,
		RouteGroupFallback: false,
	}

	called := false
	billingKey, billingMapping, switched := resolveRouteFallbackBilling(
		context.Background(),
		baseKey,
		baseMapping,
		selection,
		"claude-sonnet-4-5",
		func(_ context.Context, _ *int64, _ string) (service.ChannelMappingResult, bool) {
			called = true
			return service.ChannelMappingResult{ChannelID: 999}, false
		},
	)

	if switched || called {
		t.Fatalf("expected switched=false and resolveMapping not called for ClaudeCodeOnly fallback")
	}
	if billingKey != baseKey || billingMapping.ChannelID != 100 {
		t.Fatalf("expected original baseKey and baseMapping to be preserved")
	}
}
