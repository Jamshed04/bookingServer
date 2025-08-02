package mocks

import (
	"Prog"
	"github.com/stretchr/testify/mock"
)

type AuthorizationMock struct {
	mock.Mock
}

func (m *AuthorizationMock) CreateUser(user Prog.User) (int, error) {
	args := m.Called(user)
	return args.Int(0), args.Error(1)
}

func (m *AuthorizationMock) GetUser(email, password string) (Prog.User, error) {
	args := m.Called(email, password)
	return args.Get(0).(Prog.User), args.Error(1)
}
