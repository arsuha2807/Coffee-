package menuService

import (
	"errors"
	"strings"

	"coffee/menu/internal/models"
	"coffee/menu/internal/services/menuService/mocks"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func (s *MenuServiceSuite) TestEventValidation() {
	t := s.T()
	store := mocks.NewStorage(t)
	service := New(store, mocks.NewCache(t))
	ctx := s.ctx
	valid := models.OrderCreated{EventID: "event-1", OrderID: 1, Items: []models.Quantity{{ItemID: 1, Quantity: 2}}}
	store.EXPECT().ApplyEvent(mock.Anything, valid).Return(nil).Once()
	require.NoError(t, service.HandleEvent(ctx, valid))
	cases := []models.OrderCreated{
		{},
		{EventID: strings.Repeat("x", 129), OrderID: 1, Items: valid.Items},
		{EventID: "x", OrderID: 0, Items: valid.Items},
		{EventID: "x", OrderID: 1},
		{EventID: "x", OrderID: 1, Items: make([]models.Quantity, 101)},
	}
	invalidItems := [][]models.Quantity{
		{{ItemID: 0, Quantity: 1}},
		{{ItemID: 1, Quantity: 0}},
		{{ItemID: 1, Quantity: 1001}},
		{{ItemID: 1, Quantity: 1}, {ItemID: 1, Quantity: 1}},
	}
	for _, items := range invalidItems {
		cases = append(cases, models.OrderCreated{EventID: "x", OrderID: 1, Items: items})
	}
	for _, event := range cases {
		require.ErrorIs(t, service.HandleEvent(ctx, event), models.ErrInvalid)
	}
	dbErr := errors.New("database down")
	store.EXPECT().ApplyEvent(mock.Anything, valid).Return(dbErr).Once()
	require.ErrorIs(t, service.HandleEvent(ctx, valid), dbErr)
}
