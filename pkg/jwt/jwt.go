package jwt

import (
	"errors"
	"github.com/azmiagr/lms-project/entity"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Interface interface {
	CreateJWTToken(userID uuid.UUID, roleName string, userType string) (string, error)
	ValidateToken(tokenString string) (uuid.UUID, string, error)
	ValidateTokenWithRole(tokenString string) (uuid.UUID, string, string, error)
	CreateRegistrationSessionToken(email string, verified bool) (string, error)
	ValidateRegistrationSessionToken(tokenString string) (*RegistrationClaims, error)
	GetLoginUser(c *gin.Context) (*entity.User, error)
}

type jsonWebToken struct {
	SecretKey   string
	ExpiredTime time.Duration
}

type RegistrationClaims struct {
	Email    string `json:"email"`
	Verified bool   `json:"verified"`
	jwt.RegisteredClaims
}

type Claims struct {
	UserID   uuid.UUID
	RoleName string
	UserType string
	jwt.RegisteredClaims
}

func Init() Interface {
	secretKey := os.Getenv("JWT_SECRET_KEY")
	expiredTime, err := strconv.Atoi(os.Getenv("JWT_EXP_TIME"))
	if err != nil {
		log.Fatalf("error init jwt %v", err)
	}

	return &jsonWebToken{
		SecretKey:   secretKey,
		ExpiredTime: time.Duration(expiredTime) * time.Hour,
	}
}

func (j *jsonWebToken) CreateJWTToken(userID uuid.UUID, roleName string, userType string) (string, error) {
	claims := &Claims{
		UserID:   userID,
		RoleName: roleName,
		UserType: userType,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(j.ExpiredTime)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(j.SecretKey))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func (j *jsonWebToken) ValidateToken(tokenString string) (uuid.UUID, string, error) {
	var (
		claim  Claims
		userID uuid.UUID
	)

	token, err := jwt.ParseWithClaims(tokenString, &claim, func(t *jwt.Token) (interface{}, error) {
		return []byte(j.SecretKey), nil
	})

	if err != nil {
		return userID, "", err
	}

	if !token.Valid {
		return userID, "", errors.New("token is not valid")
	}

	userID = claim.UserID
	return userID, claim.UserType, nil
}

func (j *jsonWebToken) ValidateTokenWithRole(tokenString string) (uuid.UUID, string, string, error) {
	var (
		claim  Claims
		userID uuid.UUID
	)

	token, err := jwt.ParseWithClaims(tokenString, &claim, func(t *jwt.Token) (interface{}, error) {
		return []byte(j.SecretKey), nil
	})

	if err != nil {
		return userID, "", "", err
	}

	if !token.Valid {
		return userID, "", "", errors.New("token is not valid")
	}

	userID = claim.UserID
	return userID, claim.UserType, claim.RoleName, nil
}

func (j *jsonWebToken) CreateRegistrationSessionToken(email string, verified bool) (string, error) {
	claims := &RegistrationClaims{
		Email:    email,
		Verified: verified,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)), // 15 min expiry
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(j.SecretKey))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func (j *jsonWebToken) ValidateRegistrationSessionToken(tokenString string) (*RegistrationClaims, error) {
	var claims RegistrationClaims
	token, err := jwt.ParseWithClaims(tokenString, &claims, func(t *jwt.Token) (interface{}, error) {
		return []byte(j.SecretKey), nil
	})

	if err != nil || !token.Valid {
		return nil, errors.New("invalid session token")
	}

	return &claims, nil
}

func (j *jsonWebToken) GetLoginUser(c *gin.Context) (*entity.User, error) {
	user, ok := c.Get("user")
	if !ok {
		return &entity.User{}, errors.New("failed to get user login")
	}

	return user.(*entity.User), nil
}
