package handler

import (
	"net/http"
	"strconv"
	"api-survey/internal/domain"
	"api-survey/internal/handler/middleware"
	"github.com/golang-jwt/jwt/v5"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	UserUsecase  domain.UserUsecase
	TokenManager *middleware.TokenManager // Tambahkan TokenManager ke handler
}

func NewUserHandler(uc domain.UserUsecase, tm *middleware.TokenManager) *UserHandler {
	return &UserHandler{
		UserUsecase:  uc,
		TokenManager: tm,
	}
}

// 1. LOGIN HANDLER
func (h *UserHandler) LoginUser(c *gin.Context) {
	var input struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}
	_ = jwt.SigningMethodHS256
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Panggil usecase bisnis untuk verifikasi email & password
	user, err := h.UserUsecase.Login(c.Request.Context(), input.Email, input.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Email atau password salah"})
		return
	}

	// Generate sepasang token jika login sukses
	accessToken, err := h.TokenManager.GenerateAccessToken(int64(user.ID), user.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat access token"})
		return
	}

	refreshToken, err := h.TokenManager.GenerateRefreshToken(int64(user.ID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat refresh token"})
		return
	}

	// Mengembalikan sepasang token ke client
	c.JSON(http.StatusOK, gin.H{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	})
}

// 2. REFRESH TOKEN HANDLER (Menukar Refresh Token lama dengan Access Token baru)
func (h *UserHandler) RefreshToken(c *gin.Context) {
    var input struct {
        RefreshToken string `json:"refresh_token" binding:"required"`
    }

    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    claims, err := h.TokenManager.VerifyRefreshToken(input.RefreshToken)
    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
        return
    }

    userID, _ := strconv.ParseInt(claims.Subject, 10, 64)

    user, err := h.UserUsecase.GetUserById(c.Request.Context(), int(userID))
    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "User sudah tidak aktif / tidak ditemukan"})
        return
    }

    // Perbaikan 1: Lakukan konversi int ke int64 pada user.ID
    newAccessToken, err := h.TokenManager.GenerateAccessToken(int64(user.ID), user.Email)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui token"})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "access_token": newAccessToken,
    })
}

func (h *UserHandler) Create(c *gin.Context) {
    var input struct {
        Name     string `json:"name" binding:"required"`
        Email    string `json:"email" binding:"required,email"`
        Password string `json:"password" binding:"required"`
    }

    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Memanggil Usecase dengan 4 argumen dan menampung 2 return value (_, err)
    _, err := h.UserUsecase.Create(c.Request.Context(), input.Name, input.Email, input.Password)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusCreated, gin.H{"message": "User created successfully"})
}

func (h *UserHandler) GetAll(c *gin.Context) {
	users, err := h.UserUsecase.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, users)
}
