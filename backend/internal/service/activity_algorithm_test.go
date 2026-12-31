package service

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestSplitRandomPool(t *testing.T) {
	t.Run("single winner receives full pool", func(t *testing.T) {
		got := SplitRandomPool(123.45, 1, func() float64 { return 0.3 })
		require.Equal(t, []float64{123.45}, got)
	})

	t.Run("multiple winners follow 25%-60% remaining rule and conserve total", func(t *testing.T) {
		samples := []float64{0, 0.5, 1, 0.25}
		idx := 0
		got := SplitRandomPool(100, 4, func() float64 {
			v := samples[idx%len(samples)]
			idx++
			return v
		})
		require.Len(t, got, 4)

		remaining := 100.0
		sum := 0.0
		for i := 0; i < len(got); i++ {
			require.Greater(t, got[i], 0.0)
			if i < len(got)-1 {
				require.GreaterOrEqual(t, got[i], math.Round(remaining*0.25*100)/100-0.01)
				require.LessOrEqual(t, got[i], math.Round(remaining*0.60*100)/100+0.01)
			}
			remaining = math.Round((remaining-got[i])*100) / 100
			sum += got[i]
		}
		require.InDelta(t, 100, sum, 0.0001)
	})

	t.Run("tiny pool guarantees every winner gets at least 0.01", func(t *testing.T) {
		got := SplitRandomPool(0.03, 3, func() float64 { return 1 })
		require.Equal(t, []float64{0.01, 0.01, 0.01}, got)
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

	t.Run("random_pool caps winners by active user count", func(t *testing.T) {
		got := ComputeLotteryRewards(
			ActivityConfig{LotteryMode: LotteryModeRandomPool, WinnerCount: 5, TotalAmount: 60},
			users,
			func() float64 { return 0.5 },
			identityShuffle,
		)
		require.Len(t, got, 3)
		total := 0.0
		for _, r := range got {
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
