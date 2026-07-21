package middleware

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"api-survey/internal/config"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type CustomClaims struct {
	UserID int64  `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

// TokenManager mengelola pembuatan dan verifikasi token dengan membaca config aktif
type TokenManager struct {
	cfg *config.Config
}

func NewTokenManager(cfg *config.Config) *TokenManager {
	return &TokenManager{cfg: cfg}
}

// GenerateAccessToken membuat token jangka pendek (24 jam)
func (tm *TokenManager) GenerateAccessToken(userID int64, email string) (string, error) {
	claims := CustomClaims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(tm.cfg.JWTSecret))
}

// GenerateRefreshToken membuat token jangka panjang (7 hari) untuk mendapatkan Access Token baru
func (tm *TokenManager) GenerateRefreshToken(userID int64) (string, error) {
	claims := jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		Subject:   string(userID), // Menyimpan User ID dalam bentuk string di field standard 'sub'
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(tm.cfg.JWTRefreshSecret))
}

// VerifyRefreshToken memvalidasi refresh token yang dikirim client
func (tm *TokenManager) VerifyRefreshToken(tokenString string) (*jwt.RegisteredClaims, error) {
	claims := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("metode enkripsi tidak valid")
		}
		return []byte(tm.cfg.JWTRefreshSecret), nil
	})

	if err != nil || !token.Valid {
		return nil, errors.New("refresh token tidak valid atau kedaluwarsa")
	}
	return claims, nil
}

// AuthMiddleware memproteksi rute privat menggunakan Access Token
func (tm *TokenManager) AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Header otorisasi diperlukan"})
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Format harus Bearer <token>"})
			return
		}

		claims := &CustomClaims{}
		token, err := jwt.ParseWithClaims(parts[1], claims, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("metode enkripsi tidak valid")
			}
			return []byte(tm.cfg.JWTSecret), nil
		})

		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Access token tidak valid atau kedaluwarsa"})
			return
		}

		// Simpan data di konteks Gin
		c.Set("userID", claims.UserID)
		c.Set("userEmail", claims.Email)
		c.Next()
	}
}
