package menuService

import (
	"errors"
	"strings"

	"coffee/menu/internal/models"
	"coffee/menu/internal/services/menuService/mocks"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func (s *MenuServiceSuite) TestListCacheAndFallback() {
	items := []models.MenuItem{{ID: 1}}
	cacheErr, dbErr := errors.New("redis down"), errors.New("postgres down")
	cases := []struct {
		name                    string
		cacheErr, dbErr, setErr error
	}{
		{"cache hit", nil, nil, nil},
		{"cache miss", cacheErr, nil, nil},
		{"cache down", cacheErr, nil, cacheErr},
		{"database down", cacheErr, dbErr, nil},
	}
	for _, tc := range cases {
		s.Run(tc.name, func() {
			t := s.T()
			store, cache := mocks.NewStorage(t), mocks.NewCache(t)
			cache.EXPECT().Get(mock.Anything).Return(items, tc.cacheErr).Once()
			if tc.cacheErr != nil {
				store.EXPECT().ListMenu(mock.Anything).Return(items, tc.dbErr).Once()
				if tc.dbErr == nil {
					cache.EXPECT().Set(mock.Anything, items).Return(tc.setErr).Once()
				}
			}
			got, err := New(store, cache).List(s.ctx)
			require.ErrorIs(t, err, tc.dbErr)
			if err == nil {
				require.Equal(t, items, got)
			}
		})
	}
}

func (s *MenuServiceSuite) TestSave() {
	cacheErr, dbErr := errors.New("cache down"), errors.New("database down")
	for _, tc := range []struct {
		name            string
		cacheErr, dbErr error
	}{
		{"success", nil, nil},
		{"cache down", cacheErr, nil},
		{"database down", nil, dbErr},
	} {
		s.Run(tc.name, func() {
			t := s.T()
			store, cache := mocks.NewStorage(t), mocks.NewCache(t)
			input := models.MenuInput{Name: "Чай", PriceKopecks: 10000, Available: true}
			want := models.MenuItem{ID: 1, Name: input.Name, PriceKopecks: input.PriceKopecks, Available: true}
			store.EXPECT().CreateMenuItem(mock.Anything, input).Return(want, tc.dbErr).Once()
			if tc.dbErr == nil {
				cache.EXPECT().Delete(mock.Anything).Return(tc.cacheErr).Once()
			}
			input.Name = "  Чай  "
			item, err := New(store, cache).Save(s.ctx, 0, input)
			require.ErrorIs(t, err, tc.dbErr)
			if err == nil {
				require.Equal(t, want, item)
			}
		})
	}
}

func (s *MenuServiceSuite) TestSaveExistingItem() {
	t := s.T()
	store, cache := mocks.NewStorage(t), mocks.NewCache(t)
	input := models.MenuInput{Name: "Латте", PriceKopecks: 25000, Available: false}
	want := models.MenuItem{ID: 1, Name: input.Name, PriceKopecks: input.PriceKopecks, Available: false}
	store.EXPECT().UpdateMenuItem(mock.Anything, int64(1), input).Return(want, nil).Once()
	cache.EXPECT().Delete(mock.Anything).Return(nil).Once()
	item, err := New(store, cache).Save(s.ctx, 1, input)
	require.NoError(t, err)
	require.Equal(t, want, item)
	store.AssertNotCalled(t, "GetMenuItems", mock.Anything, mock.Anything)
}

func (s *MenuServiceSuite) TestSaveMissingItem() {
	t := s.T()
	store, cache := mocks.NewStorage(t), mocks.NewCache(t)
	input := models.MenuInput{Name: "Латте", PriceKopecks: 25000, Available: true}
	store.EXPECT().UpdateMenuItem(mock.Anything, int64(1), input).Return(models.MenuItem{}, models.ErrNotFound).Once()
	_, err := New(store, cache).Save(s.ctx, 1, input)
	require.ErrorIs(t, err, models.ErrNotFound)
	cache.AssertNotCalled(t, "Delete", mock.Anything)
}

func (s *MenuServiceSuite) TestMenuValidation() {
	t := s.T()
	store := mocks.NewStorage(t)
	service := New(store, mocks.NewCache(t))
	ctx := s.ctx
	invalidInputs := []models.MenuInput{
		{},
		{Name: " ", PriceKopecks: 1},
		{Name: strings.Repeat("я", 121), PriceKopecks: 1},
		{Name: "Кофе", PriceKopecks: 0},
		{Name: "Кофе", PriceKopecks: 1_000_000_001},
	}
	for _, input := range invalidInputs {
		_, err := service.Save(ctx, 0, input)
		require.ErrorIs(t, err, models.ErrInvalid)
	}
	_, err := service.Save(ctx, -1, models.MenuInput{Name: "Кофе", PriceKopecks: 1})
	require.ErrorIs(t, err, models.ErrInvalid)
	for _, ids := range [][]int64{nil, {}, make([]int64, 101), {0}, {-1}} {
		_, err := service.GetItems(ctx, ids)
		require.ErrorIs(t, err, models.ErrInvalid)
	}
	store.EXPECT().GetMenuItems(mock.Anything, []int64{1}).Return(nil, nil).Once()
	store.EXPECT().Stats(mock.Anything).Return([]models.Stat{{ItemID: 1, OrderedQuantity: 2}}, nil).Once()
	_, err = service.GetItems(ctx, []int64{1})
	require.NoError(t, err)
	_, err = service.Stats(ctx)
	require.NoError(t, err)
}
