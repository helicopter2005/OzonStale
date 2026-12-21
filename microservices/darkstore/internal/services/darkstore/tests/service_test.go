package tests

import (
	"context"
	"testing"

	"darkstore/internal/services/darkstore"
	"darkstore/internal/services/darkstore/mocks"

	"github.com/stretchr/testify/suite"
)

type DarkstoreServiceSuite struct {
	suite.Suite
	ctx     context.Context
	storage *mocks.Storage
	cache   *mocks.Cache
	service *darkstore.Service
}

func (s *DarkstoreServiceSuite) SetupTest() {
	s.ctx = s.T().Context()
	s.storage = mocks.NewStorage(s.T())
	s.cache = mocks.NewCache(s.T())
	s.service = darkstore.NewService(s.storage, s.cache)
}

func TestDarkstoreServiceSuite(t *testing.T) {
	suite.Run(t, new(DarkstoreServiceSuite))
}
