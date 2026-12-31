package repository

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestActivityRepository_JoinsUserAvatars(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()

	repo := NewActivityRepository(db)
	startsAt := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)
	endsAt := startsAt.Add(2 * time.Hour)

	t.Run("ListActiveUsersUsageByGroups uses user_avatars.url", func(t *testing.T) {
		rows := sqlmock.NewRows([]string{"id", "username", "url", "usage_cost"}).
			AddRow(int64(7), "alice", "https://cdn.example/alice.png", 12.34)
		mock.ExpectQuery(`LEFT JOIN user_avatars ua ON ua\.user_id = u\.id`).
			WithArgs(pq.Array([]int64{1, 2}), startsAt, endsAt).
			WillReturnRows(rows)

		got, err := repo.ListActiveUsersUsageByGroups(context.Background(), []int64{1, 2}, startsAt, endsAt)
		require.NoError(t, err)
		require.Len(t, got, 1)
		require.Equal(t, int64(7), got[0].UserID)
		require.Equal(t, "alice", got[0].Username)
		require.Equal(t, "https://cdn.example/alice.png", got[0].AvatarURL)
		require.InDelta(t, 12.34, got[0].UsageCost, 0.0001)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("ListRewardsByActivityID uses user_avatars.url", func(t *testing.T) {
		now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
		rows := sqlmock.NewRows([]string{
			"id", "activity_id", "user_id",
			"username", "url",
			"rank", "tier_name", "amount", "usage_cost",
			"status", "error_message", "paid_at", "created_at",
		}).AddRow(
			int64(1), int64(9), int64(7),
			"alice", "https://cdn.example/alice.png",
			1, "一等奖", 500.0, 12.34,
			"paid", "", now, now,
		)
		mock.ExpectQuery(`LEFT JOIN user_avatars ua ON ua\.user_id = ar\.user_id`).
			WithArgs(int64(9)).
			WillReturnRows(rows)

		got, err := repo.ListRewardsByActivityID(context.Background(), 9)
		require.NoError(t, err)
		require.Len(t, got, 1)
		require.Equal(t, "https://cdn.example/alice.png", got[0].AvatarURL)
		require.Equal(t, "alice", got[0].Username)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}
