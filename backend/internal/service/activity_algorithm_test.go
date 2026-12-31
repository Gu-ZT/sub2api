package service

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestSplitRandomPool(t *testing.T) {
	t.Run("single winner receives full pool", func(t *testing.T) {
		got := SplitRandomPool(123.45, 1, 0.5, 0.01, func() float64 { return 0.3 })
		require.Equal(t, []float64{123.45}, got)
	})

	t.Run("zero fluctuation splits evenly within one cent", func(t *testing.T) {
		got := SplitRandomPool(1.00, 3, 0, 0.01, func() float64 { return 0 })
		require.Len(t, got, 3)
		sum := 0.0
		for _, v := range got {
			require.InDelta(t, 0.33, v, 0.021)
			sum += v
		}
		require.InDelta(t, 1.00, sum, 0.0001)
	})

	t.Run("each step matches basis-point integer bounds and conserves total", func(t *testing.T) {
		patterns := []struct {
			name string
			fn   func(int) float64
		}{
			{name: "all_low", fn: func(int) float64 { return 0 }},
			{name: "all_high", fn: func(int) float64 { return 1 }},
			{
				name: "mixed",
				fn: func(i int) float64 {
					samples := []float64{0, 0.5, 1, 0.25, 0.8}
					return samples[i%len(samples)]
				},
			},
		}
		cases := []struct {
			total       float64
			count       int
			fluctuation float64
			minAmount   float64
		}{
			{total: 100, count: 5, fluctuation: 0.2, minAmount: 0.01},
			{total: 100, count: 5, fluctuation: 0.5, minAmount: 5},
			{total: 100, count: 5, fluctuation: 0.9, minAmount: 10},
		}
		for _, tc := range cases {
			xInt := int64(math.Round(tc.fluctuation * 10000))
			y := int64(math.Round(tc.minAmount * 100))
			for _, p := range patterns {
				idx := 0
				got := SplitRandomPool(tc.total, tc.count, tc.fluctuation, tc.minAmount, func() float64 {
					v := p.fn(idx)
					idx++
					return v
				})
				require.Len(t, got, tc.count)

				remaining := int64(math.Round(tc.total * 100))
				for i := 0; i < tc.count; i++ {
					pick := int64(math.Round(got[i] * 100))
					if i < tc.count-1 {
						n := int64(tc.count - i)
						low := (10000 - xInt) * remaining / (10000 * n)
						if y > low {
							low = y
						}
						high := (10000 + xInt) * remaining / (10000 * n)
						maxAllowed := remaining - (n-1)*y
						if maxAllowed < high {
							high = maxAllowed
						}
						if low > high {
							low = high
						}
						require.GreaterOrEqual(t, pick, low, "tc=%+v pattern=%s step=%d", tc, p.name, i)
						require.LessOrEqual(t, pick, high, "tc=%+v pattern=%s step=%d", tc, p.name, i)
					} else {
						require.Equal(t, remaining, pick, "tc=%+v pattern=%s last step", tc, p.name)
						require.GreaterOrEqual(t, pick, y, "tc=%+v pattern=%s last >= min", tc, p.name)
					}
					remaining -= pick
				}
				require.Equal(t, int64(0), remaining)
			}
		}
	})

	t.Run("tiny pool guarantees every winner gets at least 0.01", func(t *testing.T) {
		got := SplitRandomPool(0.03, 3, 0.9, 0.01, func() float64 { return 1 })
		require.Equal(t, []float64{0.01, 0.01, 0.01}, got)
	})
}

func TestValidateAndNormalizeActivityInput_Fluctuation(t *testing.T) {
	baseStarts := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)
	baseEnds := baseStarts.Add(2 * time.Hour)
	makeInput := func(fluctuation *float64, minAmount float64) *ActivityWriteInput {
		return &ActivityWriteInput{
			Name:     "拼手气活动",
			Type:     ActivityTypeLottery,
			GroupIDs: []int64{1},
			StartsAt: baseStarts,
			EndsAt:   baseEnds,
			Config: ActivityConfig{
				LotteryMode: LotteryModeRandomPool,
				WinnerCount: 5,
				TotalAmount: 100,
				Fluctuation: fluctuation,
				MinAmount:   minAmount,
			},
		}
	}

	t.Run("nil defaults to DefaultRandomPoolFluctuation and DefaultRandomPoolMinAmount", func(t *testing.T) {
		out, err := ValidateAndNormalizeActivityInput(makeInput(nil, 0))
		require.NoError(t, err)
		require.NotNil(t, out.Config.Fluctuation)
		require.Equal(t, DefaultRandomPoolFluctuation, *out.Config.Fluctuation)
		require.Equal(t, DefaultRandomPoolMinAmount, out.Config.MinAmount)
	})

	for _, valid := range []float64{0, 0.5, 0.9999} {
		v := valid
		out, err := ValidateAndNormalizeActivityInput(makeInput(&v, 5))
		require.NoError(t, err)
		require.NotNil(t, out.Config.Fluctuation)
		require.Equal(t, valid, *out.Config.Fluctuation)
		require.Equal(t, float64(5), out.Config.MinAmount)
	}

	for _, invalid := range []float64{-0.1, 0.99999, 1.0, 1.5} {
		v := invalid
		_, err := ValidateAndNormalizeActivityInput(makeInput(&v, 0.01))
		require.Error(t, err)
	}

	t.Run("rejects min_amount exceeding fair capacity or negative", func(t *testing.T) {
		v := 0.5
		_, err := ValidateAndNormalizeActivityInput(makeInput(&v, 20.01))
		require.Error(t, err)
		_, err = ValidateAndNormalizeActivityInput(makeInput(&v, -1))
		require.Error(t, err)
	})
}

func TestComputeLotteryRewards(t *testing.T) {
	users := []ActivityActiveUser{
		{UserID: 1, Username: "u1", UsageCost: 10},
		{UserID: 2, Username: "u2", UsageCost: 20},
		{UserID: 3, Username: "u3", UsageCost: 30},
	}
	identityShuffle := func(in []ActivityActiveUser) []ActivityActiveUser {
		out := make([]ActivityActiveUser, len(in))
		copy(out, in)
		return out
	}

	t.Run("random_pool caps winners by active user count and sorts descending", func(t *testing.T) {
		fluctuation := 0.8
		samples := []float64{0.1, 0.9, 0.3}
		idx := 0
		got := ComputeLotteryRewards(
			ActivityConfig{
				LotteryMode: LotteryModeRandomPool,
				WinnerCount: 5,
				TotalAmount: 60,
				Fluctuation: &fluctuation,
			},
			users,
			func() float64 {
				v := samples[idx%len(samples)]
				idx++
				return v
			},
			identityShuffle,
		)
		require.Len(t, got, 3)
		total := 0.0
		for i, r := range got {
			require.Equal(t, i+1, r.Rank)
			if i > 0 {
				require.GreaterOrEqual(t, got[i-1].Amount, r.Amount)
			}
			total += r.Amount
		}
		require.InDelta(t, 60, total, 0.0001)
	})

	t.Run("fixed_amount distributes configured value per winner", func(t *testing.T) {
		got := ComputeLotteryRewards(
			ActivityConfig{LotteryMode: LotteryModeFixedAmount, WinnerCount: 2, FixedAmount: 200},
			users,
			nil,
			identityShuffle,
		)
		require.Len(t, got, 2)
		require.Equal(t, float64(200), got[0].Amount)
		require.Equal(t, float64(200), got[1].Amount)
	})

	t.Run("tiered prioritizes higher rank when users run short", func(t *testing.T) {
		got := ComputeLotteryRewards(
			ActivityConfig{
				LotteryMode: LotteryModeTiered,
				PrizeTiers: []ActivityPrizeTier{
					{Rank: 1, Name: "一等奖", Count: 2, Amount: 100},
					{Rank: 2, Name: "二等奖", Count: 2, Amount: 50},
				},
			},
			users,
			nil,
			identityShuffle,
		)
		require.Len(t, got, 3)
		require.Equal(t, "一等奖", got[0].TierName)
		require.Equal(t, "一等奖", got[1].TierName)
		require.Equal(t, "二等奖", got[2].TierName)
	})
}

func TestComputeUsageRankingRewards(t *testing.T) {
	users := []ActivityActiveUser{
		{UserID: 3, Username: "u3", UsageCost: 50},
		{UserID: 2, Username: "u2", UsageCost: 120},
		{UserID: 1, Username: "u1", UsageCost: 120},
	}
	got := ComputeUsageRankingRewards(
		ActivityConfig{
			PrizeTiers: []ActivityPrizeTier{
				{Rank: 1, Name: "第一名", Count: 1, Amount: 300},
				{Rank: 2, Name: "第二名", Count: 1, Amount: 200},
				{Rank: 3, Name: "第三名", Count: 2, Amount: 100},
			},
		},
		users,
	)
	require.Len(t, got, 3)
	require.Equal(t, int64(1), got[0].UserID)
	require.Equal(t, int64(2), got[1].UserID)
	require.Equal(t, int64(3), got[2].UserID)
	require.Equal(t, "第三名", got[2].TierName)
}

func TestResolveBestDiscountMultiplier(t *testing.T) {
	base := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	rules := []ActiveGroupDiscountRule{
		{ActivityID: 1, GroupID: 10, Multiplier: 0.8, StartsAt: base, EndsAt: base.Add(2 * time.Hour)},
		{ActivityID: 2, GroupID: 10, Multiplier: 0.6, StartsAt: base.Add(30 * time.Minute), EndsAt: base.Add(90 * time.Minute)},
		{ActivityID: 3, GroupID: 20, Multiplier: 1.2, StartsAt: base, EndsAt: base.Add(time.Hour)},
	}
	require.Equal(t, 1.0, ResolveBestDiscountMultiplier(rules, 10, base.Add(-time.Second)))
	require.Equal(t, 0.8, ResolveBestDiscountMultiplier(rules, 10, base))
	require.Equal(t, 0.6, ResolveBestDiscountMultiplier(rules, 10, base.Add(time.Hour)))
	require.Equal(t, 1.0, ResolveBestDiscountMultiplier(rules, 10, base.Add(2*time.Hour)))
	require.Equal(t, 1.2, ResolveBestDiscountMultiplier(rules, 20, base.Add(10*time.Minute)))
	require.Equal(t, 1.0, ResolveBestDiscountMultiplier(rules, 99, base.Add(10*time.Minute)))
}

func TestBuildActivityParticipation(t *testing.T) {
	users := []ActivityActiveUser{
		{UserID: 3, Username: "charlie", UsageCost: 15.25},
		{UserID: 2, Username: "bob", UsageCost: 50.5},
		{UserID: 1, Username: "alice", UsageCost: 50.5},
		{UserID: 4, Username: "", UsageCost: 5.0},
	}

	t.Run("user sees live ranking without usage amounts", func(t *testing.T) {
		got := BuildActivityParticipation(ActivityTypeUsageRanking, users, 2, false, 10)
		require.Equal(t, 4, got.ParticipantCount)
		require.True(t, got.CurrentUserJoined)
		require.Equal(t, 2, got.CurrentUserRank)
		require.Nil(t, got.CurrentUserUsageCost)
		require.Nil(t, got.TotalUsageCost)
		require.Len(t, got.Participants, 4)

		require.Equal(t, "alice", got.Participants[0].Username)
		require.Equal(t, 1, got.Participants[0].Rank)
		require.Equal(t, "bob", got.Participants[1].Username)
		require.Equal(t, 2, got.Participants[1].Rank)
		require.True(t, got.Participants[1].IsCurrentUser)
		require.Equal(t, "用户 #4", got.Participants[3].Username)
		for _, p := range got.Participants {
			require.Nil(t, p.UsageCost)
		}
	})

	t.Run("admin sees live ranking with exact usage amounts", func(t *testing.T) {
		got := BuildActivityParticipation(ActivityTypeUsageRanking, users, 2, true, 10)
		require.NotNil(t, got.TotalUsageCost)
		require.InDelta(t, 121.25, *got.TotalUsageCost, 0.0001)
		require.NotNil(t, got.CurrentUserUsageCost)
		require.InDelta(t, 50.5, *got.CurrentUserUsageCost, 0.0001)
		require.NotNil(t, got.Participants[0].UsageCost)
		require.InDelta(t, 50.5, *got.Participants[0].UsageCost, 0.0001)
	})

	t.Run("user lottery list is sorted by name and hides rank and usage", func(t *testing.T) {
		got := BuildActivityParticipation(ActivityTypeLottery, users, 3, false, 10)
		require.Equal(t, 4, got.ParticipantCount)
		require.True(t, got.CurrentUserJoined)
		require.Equal(t, 0, got.CurrentUserRank)
		require.Nil(t, got.TotalUsageCost)
		require.Equal(t, "alice", got.Participants[0].Username)
		require.Equal(t, "bob", got.Participants[1].Username)
		require.Equal(t, "charlie", got.Participants[2].Username)
		require.True(t, got.Participants[2].IsCurrentUser)
		for _, p := range got.Participants {
			require.Equal(t, 0, p.Rank)
			require.Nil(t, p.UsageCost)
		}
	})

	t.Run("truncation keeps full statistics", func(t *testing.T) {
		got := BuildActivityParticipation(ActivityTypeUsageRanking, users, 4, true, 2)
		require.Equal(t, 4, got.ParticipantCount)
		require.Equal(t, 4, got.CurrentUserRank)
		require.NotNil(t, got.TotalUsageCost)
		require.InDelta(t, 121.25, *got.TotalUsageCost, 0.0001)
		require.Len(t, got.Participants, 2)
	})
}
