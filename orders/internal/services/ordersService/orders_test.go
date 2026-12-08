package ordersService

import (
	"errors"

	"coffee/orders/internal/models"
	"coffee/orders/internal/services/ordersService/mocks"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func (s *OrderServiceSuite) TestCreateOrder() {
	t := s.T()
	store, menu := s.storage, s.menu
	items := []models.MenuItem{
		{ID: 1, Name: "Капучино", PriceKopecks: 22000, Available: true},
		{ID: 3, Name: "Печенье", PriceKopecks: 18000, Available: true},
	}
	menu.EXPECT().GetItems(mock.Anything, []int64{1, 3}).Return(items, nil).Once()
	want := models.Order{
		Status:       "created",
		TotalKopecks: 62000,
		Items: []models.OrderItem{
			{ItemID: 1, Name: "Капучино", PriceKopecks: 22000, Quantity: 2},
			{ItemID: 3, Name: "Печенье", PriceKopecks: 18000, Quantity: 1},
		},
	}
	saved := want
	saved.ID = 10
	store.EXPECT().SaveOrder(mock.Anything, want).Return(saved, nil).Once()
	s.producer.EXPECT().SendEvent(mock.Anything, models.OrdersCreatedTopic, "10", models.OrderCreated{EventID: "10", OrderID: 10, Items: []models.Quantity{{ItemID: 1, Quantity: 2}, {ItemID: 3, Quantity: 1}}}).Return(nil).Once()
	order, err := s.service.Create(s.ctx, models.OrderInput{Items: []models.Quantity{
		{ItemID: 1, Quantity: 2},
		{ItemID: 3, Quantity: 1},
	}})
	require.NoError(t, err)
	require.Equal(t, saved, order)
	items[0].PriceKopecks = 99999
	require.Equal(t, int64(22000), order.Items[0].PriceKopecks)
}

func (s *OrderServiceSuite) TestCreateRejectsInvalidInput() {
	cases := []struct {
		name  string
		items []models.Quantity
	}{
		{"empty", nil},
		{"too many", make([]models.Quantity, 101)},
		{"bad ID", []models.Quantity{{ItemID: 0, Quantity: 1}}},
		{"negative ID", []models.Quantity{{ItemID: -1, Quantity: 1}}},
		{"zero quantity", []models.Quantity{{ItemID: 1, Quantity: 0}}},
		{"negative quantity", []models.Quantity{{ItemID: 1, Quantity: -1}}},
		{"too much", []models.Quantity{{ItemID: 1, Quantity: 1001}}},
		{"duplicate", []models.Quantity{{ItemID: 1, Quantity: 1}, {ItemID: 1, Quantity: 1}}},
	}
	for _, tc := range cases {
		s.Run(tc.name, func() {
			t := s.T()
			store, menu := mocks.NewStorage(t), mocks.NewMenu(t)
			_, err := New(store, menu, mocks.NewEventProducer(t)).Create(s.ctx, models.OrderInput{Items: tc.items})
			require.ErrorIs(t, err, models.ErrInvalid)
			store.AssertNotCalled(t, "SaveOrder", mock.Anything, mock.Anything)
			menu.AssertNotCalled(t, "GetItems", mock.Anything, mock.Anything)
		})
	}
}

func (s *OrderServiceSuite) TestCreateDependencyFailures() {
	dbErr := errors.New("database failure")
	cases := []struct {
		name                    string
		items                   []models.MenuItem
		menuErr, storeErr, want error
	}{
		{"missing", nil, nil, nil, models.ErrConflict},
		{"unavailable", []models.MenuItem{{ID: 1, PriceKopecks: 100}}, nil, nil, models.ErrConflict},
		{"rpc down", nil, errors.New("timeout"), nil, models.ErrUnavailable},
		{"bad price", []models.MenuItem{{ID: 1, Available: true}}, nil, nil, models.ErrUnavailable},
		{"price above limit", []models.MenuItem{{ID: 1, PriceKopecks: models.MaxPriceKopecks + 1, Available: true}}, nil, nil, models.ErrUnavailable},
		{"database", []models.MenuItem{{ID: 1, PriceKopecks: 100, Available: true}}, nil, dbErr, dbErr},
	}
	for _, tc := range cases {
		s.Run(tc.name, func() {
			t := s.T()
			store, menu := mocks.NewStorage(t), mocks.NewMenu(t)
			menu.EXPECT().GetItems(mock.Anything, []int64{1}).Return(tc.items, tc.menuErr).Once()
			if tc.storeErr != nil {
				store.EXPECT().SaveOrder(mock.Anything, mock.Anything).Return(models.Order{}, tc.storeErr).Once()
			}
			_, err := New(store, menu, mocks.NewEventProducer(t)).Create(s.ctx, models.OrderInput{Items: []models.Quantity{{ItemID: 1, Quantity: 2}}})
			require.ErrorIs(t, err, tc.want)
			if tc.storeErr == nil {
				store.AssertNotCalled(t, "SaveOrder", mock.Anything, mock.Anything)
			}
		})
	}
}

func (s *OrderServiceSuite) TestMaximumOrderTotal() {
	t := s.T()
	store, menu := s.storage, s.menu
	var ids []int64
	var items []models.MenuItem
	var input models.OrderInput
	want := models.Order{Status: "created", TotalKopecks: 100_000_000_000_000}
	for id := int64(1); id <= 100; id++ {
		ids = append(ids, id)
		items = append(items, models.MenuItem{ID: id, PriceKopecks: models.MaxPriceKopecks, Available: true})
		input.Items = append(input.Items, models.Quantity{ItemID: id, Quantity: 1000})
		want.Items = append(want.Items, models.OrderItem{ItemID: id, PriceKopecks: models.MaxPriceKopecks, Quantity: 1000})
	}
	menu.EXPECT().GetItems(mock.Anything, ids).Return(items, nil).Once()
	want.ID = 10
	saved := want
	want.ID = 0
	store.EXPECT().SaveOrder(mock.Anything, want).Return(saved, nil).Once()
	s.producer.EXPECT().SendEvent(mock.Anything, models.OrdersCreatedTopic, "10", mock.Anything).Return(nil).Once()
	order, err := s.service.Create(s.ctx, input)
	require.NoError(t, err)
	require.Equal(t, saved, order)
}

func (s *OrderServiceSuite) TestStatuses() {
	cases := []struct {
		from, to string
		want     error
	}{
		{"created", "preparing", nil},
		{"preparing", "ready", nil},
		{"created", "ready", models.ErrConflict},
		{"ready", "preparing", models.ErrConflict},
		{"preparing", "preparing", models.ErrConflict},
		{"created", "cancelled", models.ErrInvalid},
	}
	for _, tc := range cases {
		s.Run(tc.from+" to "+tc.to, func() {
			t := s.T()
			store := mocks.NewStorage(t)
			if tc.want != models.ErrInvalid {
				store.EXPECT().GetOrder(mock.Anything, int64(1)).Return(models.Order{ID: 1, Status: tc.from}, nil).Once()
			}
			if tc.want == nil {
				store.EXPECT().SetStatus(mock.Anything, int64(1), tc.from, tc.to).Return(models.Order{ID: 1, Status: tc.to}, nil).Once()
			}
			order, err := New(store, mocks.NewMenu(t), mocks.NewEventProducer(t)).ChangeStatus(s.ctx, 1, tc.to)
			require.ErrorIs(t, err, tc.want)
			if err == nil {
				require.Equal(t, tc.to, order.Status)
			}
		})
	}
}

func (s *OrderServiceSuite) TestChangeStatusErrors() {
	t := s.T()
	s.storage.EXPECT().GetOrder(mock.Anything, int64(1)).Return(models.Order{}, models.ErrNotFound).Once()
	_, err := s.service.ChangeStatus(s.ctx, 1, "preparing")
	require.ErrorIs(t, err, models.ErrNotFound)
	_, err = s.service.ChangeStatus(s.ctx, 0, "preparing")
	require.ErrorIs(t, err, models.ErrInvalid)
}

func (s *OrderServiceSuite) TestGetOrderErrors() {
	t := s.T()
	s.storage.EXPECT().GetOrder(mock.Anything, int64(1)).Return(models.Order{}, models.ErrNotFound).Once()
	_, err := s.service.Get(s.ctx, 0)
	require.ErrorIs(t, err, models.ErrInvalid)
	_, err = s.service.Get(s.ctx, 1)
	require.ErrorIs(t, err, models.ErrNotFound)
}

func (s *OrderServiceSuite) TestListOrdersError() {
	t := s.T()
	s.storage.EXPECT().ListOrders(mock.Anything).Return(nil, models.ErrNotFound).Once()
	_, err := s.service.List(s.ctx)
	require.ErrorIs(t, err, models.ErrNotFound)
}

func (s *OrderServiceSuite) TestProducerFailure() {
	item := models.MenuItem{ID: 1, Name: "Чай", PriceKopecks: 100, Available: true}
	input := models.OrderInput{Items: []models.Quantity{{ItemID: 1, Quantity: 1}}}
	want := models.Order{ID: 5, Status: "created", TotalKopecks: 100, Items: []models.OrderItem{{ItemID: 1, Name: "Чай", PriceKopecks: 100, Quantity: 1}}}
	s.menu.EXPECT().GetItems(s.ctx, []int64{1}).Return([]models.MenuItem{item}, nil).Once()
	s.storage.EXPECT().SaveOrder(s.ctx, mock.Anything).Return(want, nil).Once()
	s.producer.EXPECT().SendEvent(s.ctx, models.OrdersCreatedTopic, "5", mock.Anything).Return(errors.New("kafka down")).Once()
	got, err := s.service.Create(s.ctx, input)
	require.NoError(s.T(), err)
	require.Equal(s.T(), want, got)
}

func (s *OrderServiceSuite) TestGetAndListOrders() {
	order := models.Order{ID: 1, Status: "created", TotalKopecks: 25000}
	s.storage.EXPECT().GetOrder(s.ctx, int64(1)).Return(order, nil).Once()
	s.storage.EXPECT().ListOrders(s.ctx).Return([]models.Order{order}, nil).Once()
	got, err := s.service.Get(s.ctx, 1)
	require.NoError(s.T(), err)
	require.Equal(s.T(), order, got)
	orders, err := s.service.List(s.ctx)
	require.NoError(s.T(), err)
	require.Equal(s.T(), []models.Order{order}, orders)
}
