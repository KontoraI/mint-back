package service

import (
	"context"
	"os"
	"time"

	"github.com/KontoraI/mint-back/internal/auth-service/repository"
	"github.com/KontoraI/mint-back/pkg/models"

	"github.com/KontoraI/mint-back/pkg/jwtutil"
	"github.com/golang-jwt/jwt"
)

const (
	accessTokenTTL  = 12 * time.Hour
	refreshTokenTTL = 30 * 24 * time.Hour
)

type AuthService struct {
	repo repository.Authorization
}

func NewAuthService(repo repository.Authorization) *AuthService {
	return &AuthService{repo}
}

func (s *AuthService) SignUp(ctx context.Context, clientSalt, serverSalt, passwordHash, username, encryptedKey, publicKey string) (models.User, error) {
	userID, err := s.repo.CreateUser(ctx, username, passwordHash, clientSalt, serverSalt, encryptedKey, publicKey)

	if err != nil {
		return models.User{}, err
	}

	return models.User{ID: userID, Username: username}, nil
}

func (s *AuthService) GetUserSalt(ctx context.Context, username string) (string, string, error) {
	clientSalt, serverSalt, err := s.repo.GetUserSalt(ctx, username)

	if err != nil {
		return "", "", err
	}

	return clientSalt, serverSalt, nil
}

func (s *AuthService) SignIn(ctx context.Context, username, passwordHash, deviceID string) (string, string, int64, models.User, error) {

	userID, err := s.repo.CheckUserCredentials(ctx, username, passwordHash)
	if err != nil {
		return "", "", 0, models.User{}, err
	}

	aToken, rToken, expiresAtRefresh, err := s.generateTokens(ctx, username, userID, deviceID)
	if err != nil {
		return "", "", 0, models.User{}, err
	}

	encryptedKey, publicKey, err := s.repo.GetUserKeys(ctx, username, passwordHash)
	if err != nil {
		return "", "", 0, models.User{}, err
	}

	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return "", "", 0, models.User{}, err
	}

	user.ID = userID
	user.EncryptedKey = encryptedKey
	user.PublicKey = publicKey

	return aToken, rToken, expiresAtRefresh, user, nil
}

func (s *AuthService) RefreshToken(ctx context.Context, token string, deviceID string) (string, string, int64, error) {
	userID, username, err := jwtutil.ParseToken(token)

	if err != nil {
		return "", "", 0, err
	}

	accessToken, refreshToken, expiresAtRefresh, err := s.generateTokens(ctx, username, userID, deviceID)

	if err != nil {
		return "", "", 0, err
	}

	return accessToken, refreshToken, expiresAtRefresh, nil
}

// func (s *AuthService) generatePasswordHash(password string) string {
// 	hash := sha1.New()
// 	hash.Write([]byte(password))

// 	return fmt.Sprintf("%x", hash.Sum([]byte(os.Getenv("SALT"))))
// }

func (s *AuthService) generateTokens(ctx context.Context, username string, userID int, deviceID string) (string, string, int64, error) {

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, &jwtutil.TokenClaims{
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().Add(accessTokenTTL).Unix(),
			IssuedAt:  time.Now().Unix(),
		},
		UserID:   userID,
		Username: username,
	})

	expiresAtRefresh := time.Now().Add(refreshTokenTTL).Unix()

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, &jwtutil.TokenClaims{
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: expiresAtRefresh,
			IssuedAt:  time.Now().Unix(),
		},
		UserID:   userID,
		Username: username,
	})

	signingKey := os.Getenv("SIGNING_KEY")

	aToken, err := accessToken.SignedString([]byte(signingKey))
	if err != nil {
		return "", "", 0, err
	}
	rToken, err := refreshToken.SignedString([]byte(signingKey))
	if err != nil {
		return "", "", 0, err
	}

	s.repo.SaveRefreshToken(ctx, userID, deviceID, rToken, expiresAtRefresh)

	return aToken, rToken, expiresAtRefresh, nil

}
