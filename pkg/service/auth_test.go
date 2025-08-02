package service

import (
	"Prog"
	"Prog/pkg/repository/mocks"
	"errors"
	"github.com/stretchr/testify/assert"
	"testing"
	"time"

	"github.com/dgrijalva/jwt-go"
)

func TestAuthService_CreateUser(t *testing.T) {
	mockRepo := new(mocks.AuthorizationMock)
	service := NewAuthService(mockRepo)

	inputUser := Prog.User{
		Email:    "test@example.com",
		Password: "12345",
	}

	hashedUser := inputUser
	hashedUser.Password = generatePasswordHash(inputUser.Password)

	mockRepo.
		On("CreateUser", hashedUser).
		Return(1, nil)

	id, err := service.CreateUser(inputUser)

	assert.NoError(t, err)
	assert.Equal(t, 1, id)

	mockRepo.AssertExpectations(t)
}

func TestAuthService_GenerateToken_Success(t *testing.T) {
	mockRepo := new(mocks.AuthorizationMock)
	service := NewAuthService(mockRepo)

	email := "test@example.com"
	password := "12345"
	hashedPassword := generatePasswordHash(password)

	mockUser := Prog.User{
		User_id: 1,
		Role:    "user",
		Email:   email,
	}

	mockRepo.
		On("GetUser", email, hashedPassword).
		Return(mockUser, nil)

	token, err := service.GenerateToken(email, password)

	assert.NoError(t, err)
	assert.NotEmpty(t, token)

	mockRepo.AssertExpectations(t)
}

func TestAuthService_GenerateToken_Fail(t *testing.T) {
	mockRepo := new(mocks.AuthorizationMock)
	service := NewAuthService(mockRepo)

	email := "wrong@example.com"
	password := "wrongpass"

	mockRepo.
		On("GetUser", email, generatePasswordHash(password)).
		Return(Prog.User{}, errors.New("user not found"))

	token, err := service.GenerateToken(email, password)

	assert.Error(t, err)
	assert.Empty(t, token)

	mockRepo.AssertExpectations(t)
}

func TestAuthService_ParseToken(t *testing.T) {
	service := &AuthService{}

	// Создание валидного токена
	claims := tokenClaims{
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().Add(tokenTTL).Unix(),
			IssuedAt:  time.Now().Unix(),
		},
		UserId: 42,
		Role:   "admin",
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(signinKey))
	assert.NoError(t, err)

	// Проверка парсинга
	userID, role, err := service.ParseToken(signedToken)

	assert.NoError(t, err)
	assert.Equal(t, 42, userID)
	assert.Equal(t, "admin", role)
}

func Test_generatePasswordHash(t *testing.T) {
	pass := "securepassword"
	hash1 := generatePasswordHash(pass)
	hash2 := generatePasswordHash(pass)

	assert.NotEmpty(t, hash1)
	assert.Equal(t, hash1, hash2)
}
