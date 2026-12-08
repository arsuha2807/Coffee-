package ordersService

import (
	"context"
	"testing"

	"coffee/orders/internal/services/ordersService/mocks"

	"github.com/stretchr/testify/suite"
)

type OrderServiceSuite struct {
	suite.Suite
	ctx      context.Context
	storage  *mocks.Storage
	menu     *mocks.Menu
	producer *mocks.EventProducer
	service  *Service
}

func (s *OrderServiceSuite) SetupTest() {
	s.ctx = context.Background()
	s.storage = mocks.NewStorage(s.T())
	s.menu = mocks.NewMenu(s.T())
	s.producer = mocks.NewEventProducer(s.T())
	s.service = New(s.storage, s.menu, s.producer)
}

func TestOrderServiceSuite(t *testing.T) {
	suite.Run(t, new(OrderServiceSuite))
}
