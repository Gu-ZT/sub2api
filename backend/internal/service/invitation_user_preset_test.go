package service

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func presetStrPtr(v string) *string {
	return &v
}

func presetIntPtr(v int) *int {
	return &v
}

func presetBoolPtr(v bool) *bool {
	return &v
}

func presetFloatPtr(v float64) *float64 {
	return &v
}

func TestInvitationUserPresetNormalizeAndValidate(t *testing.T) {
	t.Run("nil and empty values normalize to nil", func(t *testing.T) {
		var nilPreset *InvitationUserPreset
		got, err := nilPreset.NormalizeAndValidate()
		require.NoError(t, err)
		require.Nil(t, got)

		empty := &InvitationUserPreset{
			Username:             presetStrPtr("   "),
			Role:                 presetStrPtr("  "),
			Notes:                presetStrPtr("\t\n"),
			AllowedGroups:        []int64{0, -2},
			RestrictPublicGroups: presetBoolPtr(false),
			GroupRates:           map[int64]*float64{0: presetFloatPtr(1.2), 3: nil},
			CustomAttributes:     map[int64]string{0: "x", 1: "  ", 2: "[]"},
		}
		got, err = empty.NormalizeAndValidate()
		require.NoError(t, err)
		require.Nil(t, got)
	})

	t.Run("normalizes valid fields and keeps zero limits", func(t *testing.T) {
		in := &InvitationUserPreset{
			Username:             presetStrPtr("  alice  "),
			Role:                 presetStrPtr("admin"),
			Notes:                presetStrPtr("vip invite"),
			Concurrency:          presetIntPtr(0),
			RPMLimit:             presetIntPtr(0),
			AllowedGroups:        []int64{5, 3, 5, -1, 3},
			RestrictPublicGroups: presetBoolPtr(true),
			GroupRates:           map[int64]*float64{5: presetFloatPtr(0.5), 8: nil},
			CustomAttributes:     map[int64]string{2: "vip", 1: "[]"},
		}
		got, err := in.NormalizeAndValidate()
		require.NoError(t, err)
		require.NotNil(t, got)
		require.Equal(t, "alice", *got.Username)
		require.Equal(t, RoleAdmin, *got.Role)
		require.Equal(t, "vip invite", *got.Notes)
		require.Equal(t, 0, *got.Concurrency)
		require.Equal(t, 0, *got.RPMLimit)
		require.Equal(t, []int64{5, 3}, got.AllowedGroups)
		require.True(t, *got.RestrictPublicGroups)
		require.Len(t, got.GroupRates, 1)
		require.Equal(t, 0.5, *got.GroupRates[5])
		require.Equal(t, map[int64]string{2: "vip"}, got.CustomAttributes)
	})

	t.Run("rejects invalid fields", func(t *testing.T) {
		cases := []*InvitationUserPreset{
			{Username: presetStrPtr(strings.Repeat("a", 101))},
			{Role: presetStrPtr("superadmin")},
			{Concurrency: presetIntPtr(-1)},
			{RPMLimit: presetIntPtr(-5)},
			{GroupRates: map[int64]*float64{2: presetFloatPtr(0)}},
			{GroupRates: map[int64]*float64{2: presetFloatPtr(-0.1)}},
		}
		for _, tc := range cases {
			_, err := tc.NormalizeAndValidate()
			require.Error(t, err)
		}
	})
}
