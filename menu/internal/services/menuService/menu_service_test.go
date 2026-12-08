package menuService

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"
)

type MenuServiceSuite struct {
	suite.Suite
	ctx context.Context
}

func (s *MenuServiceSuite) SetupTest() {
	s.ctx = context.Background()
}

func TestMenuServiceSuite(t *testing.T) {
	suite.Run(t, new(MenuServiceSuite))
}
