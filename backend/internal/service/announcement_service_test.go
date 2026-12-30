package service

import (
	"context"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/stretchr/testify/require"
)

type announcementRepoStub struct {
	item *Announcement
}

type announcementUserPage struct {
	UserRepository
	users   []User
	filters UserListFilters
}

func (p *announcementUserPage) ListWithFilters(_ context.Context, _ pagination.PaginationParams, filters UserListFilters) ([]User, *pagination.PaginationResult, error) {
	p.filters = filters
	return p.users, &pagination.PaginationResult{}, nil
}

type announcementReadPage struct {
	AnnouncementReadRepository
	ids []int64
}

func (r *announcementReadPage) GetReadMapByUsers(_ context.Context, _ int64, ids []int64) (map[int64]time.Time, error) {
	r.ids = ids
	return map[int64]time.Time{2: time.Now()}, nil
}

func TestAnnouncementReadStatusUsesPreloadedSubscriptions(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		users := &announcementUserPage{users: make([]User, 20)}
		for i := range users.users {
			users.users[i].ID = int64(i + 1)
		}
		reads := &announcementReadPage{}
		ann := &Announcement{}
		// A nil subscription repo ensures no per-user lookup can succeed.
		svc := NewAnnouncementService(&announcementRepoStub{item: ann}, reads, users, nil)
		list := func() []AnnouncementUserReadStatus {
			rows, _, err := svc.ListUserReadStatus(context.Background(), 1, pagination.PaginationParams{Page: 1, PageSize: 20}, "  user ")
			require.NoError(t, err)
			require.Equal(t, "user", users.filters.Search)
			require.NotNil(t, users.filters.IncludeSubscriptions)
			return rows
		}
		rows := list()
		require.False(t, *users.filters.IncludeSubscriptions)
		require.Len(t, reads.ids, 20)
		require.Len(t, rows, 20)
		require.Nil(t, rows[0].ReadAt)
		require.NotNil(t, rows[1].ReadAt)
		for _, row := range rows {
			require.True(t, row.Eligible)
		}

		ann.Targeting.AnyOf = []AnnouncementConditionGroup{{AllOf: []AnnouncementCondition{
			{Type: AnnouncementConditionTypeBalance, Operator: AnnouncementOperatorGT, Value: 5},
		}}}
		require.False(t, list()[0].Eligible)
		require.False(t, *users.filters.IncludeSubscriptions)
		ann.Targeting.AnyOf = append(ann.Targeting.AnyOf, AnnouncementConditionGroup{AllOf: []AnnouncementCondition{
			{Type: AnnouncementConditionTypeSubscription, Operator: AnnouncementOperatorIn, GroupIDs: []int64{7}},
		}})
		now := time.Now()
		for i, sub := range []UserSubscription{
			{GroupID: 7, Status: SubscriptionStatusActive, ExpiresAt: now.Add(time.Hour)},
			{GroupID: 7, Status: SubscriptionStatusActive, ExpiresAt: now},
			{GroupID: 7, Status: SubscriptionStatusExpired, ExpiresAt: now.Add(time.Hour)},
			{GroupID: 8, Status: SubscriptionStatusActive, ExpiresAt: now.Add(time.Hour)},
		} {
			users.users[i].Subscriptions = []UserSubscription{sub}
		}
		rows = list()
		require.True(t, *users.filters.IncludeSubscriptions)
		for i, row := range rows {
			require.Equal(t, i == 0, row.Eligible)
		}
		users.users = nil
		reads.ids = nil
		require.Empty(t, list())
		require.Nil(t, reads.ids)
	})
}

func (s *announcementRepoStub) Create(_ context.Context, a *Announcement) error {
	s.item = a
	return nil
}

func (s *announcementRepoStub) GetByID(_ context.Context, _ int64) (*Announcement, error) {
	if s.item == nil {
		return nil, ErrAnnouncementNotFound
	}
	return s.item, nil
}

func (s *announcementRepoStub) Update(_ context.Context, a *Announcement) error {
	s.item = a
	return nil
}

func (*announcementRepoStub) Delete(context.Context, int64) error {
	return nil
}

func (*announcementRepoStub) List(context.Context, pagination.PaginationParams, AnnouncementListFilters) ([]Announcement, *pagination.PaginationResult, error) {
	return nil, nil, nil
}

func (*announcementRepoStub) ListActive(context.Context, time.Time) ([]Announcement, error) {
	return nil, nil
}

func TestAnnouncementServiceCreateRejectsEqualStartEndTimes(t *testing.T) {
	repo := &announcementRepoStub{}
	svc := NewAnnouncementService(repo, nil, nil, nil)
	now := time.Unix(1776790020, 0)

	_, err := svc.Create(context.Background(), &CreateAnnouncementInput{
		Title:      "公告",
		Content:    "内容",
		Status:     AnnouncementStatusActive,
		NotifyMode: AnnouncementNotifyModePopup,
		StartsAt:   &now,
		EndsAt:     &now,
	})
	require.ErrorIs(t, err, ErrAnnouncementInvalidSchedule)
}

func TestAnnouncementServiceUpdateRejectsEqualStartEndTimes(t *testing.T) {
	repo := &announcementRepoStub{
		item: &Announcement{
			ID:         1,
			Title:      "公告",
			Content:    "内容",
			Status:     AnnouncementStatusActive,
			NotifyMode: AnnouncementNotifyModePopup,
		},
	}
	svc := NewAnnouncementService(repo, nil, nil, nil)
	now := time.Unix(1776790020, 0)
	startsAt := &now
	endsAt := &now

	_, err := svc.Update(context.Background(), 1, &UpdateAnnouncementInput{
		StartsAt: &startsAt,
		EndsAt:   &endsAt,
	})
	require.ErrorIs(t, err, ErrAnnouncementInvalidSchedule)
}

func TestAnnouncementUnicodeTitleLimit(t *testing.T) {
	repo := &announcementRepoStub{}
	svc := NewAnnouncementService(repo, nil, nil, nil)
	ctx := context.Background()
	title := strings.Repeat("公告", 99) + "🎉新"
	a, err := svc.Create(ctx, &CreateAnnouncementInput{Title: title, Content: "正文"})
	require.NoError(t, err)
	require.Equal(t, title, a.Title)
	_, err = svc.Update(ctx, 1, &UpdateAnnouncementInput{Title: &title})
	require.NoError(t, err)
	title += "长"
	_, err = svc.Update(ctx, 1, &UpdateAnnouncementInput{Title: &title})
	require.ErrorIs(t, err, ErrAnnouncementInvalidTitle)
	_, err = svc.Create(ctx, &CreateAnnouncementInput{Title: title, Content: "正文"})
	require.ErrorIs(t, err, ErrAnnouncementInvalidTitle)
}
