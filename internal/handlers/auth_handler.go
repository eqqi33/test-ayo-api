package handlers

import (
	"log"
	"net/http"

	"test-ayo/internal/models"
	"test-ayo/internal/services"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService services.AuthService
}

func NewAuthHandler(authService services.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// Register godoc
// @Summary      Daftar admin baru
// @Description  Mendaftarkan akun admin untuk mengakses API
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body  body      models.RegisterRequest           true  "Data registrasi"
// @Success      201   {object}  models.SwaggerRegisterResponse
// @Failure      400   {object}  models.ErrorResponse
// @Failure      409   {object}  models.ErrorResponse  "Email sudah terdaftar"
// @Failure      500   {object}  models.ErrorResponse
// @Router       /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.Error("invalid request: "+err.Error()))
		return
	}

	user, err := h.authService.Register(c.Request.Context(), req.Name, req.Email, req.Password)
	if err != nil {
		if err.Error() == "email already registered" {
			c.JSON(http.StatusConflict, models.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] Register: %v", err)
		c.JSON(http.StatusInternalServerError, models.Error("internal server error"))
		return
	}

	c.JSON(http.StatusCreated, models.Success("admin registered successfully", gin.H{
		"id":    user.ID,
		"name":  user.Name,
		"email": user.Email,
	}))
}

// Login godoc
// @Summary      Login
// @Description  Login dengan email dan password, mendapatkan JWT token
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body  body      models.LoginRequest          true  "Kredensial login"
// @Success      200   {object}  models.SwaggerLoginResponse
// @Failure      400   {object}  models.ErrorResponse
// @Failure      401   {object}  models.ErrorResponse
// @Router       /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.Error("invalid request: "+err.Error()))
		return
	}

	token, user, err := h.authService.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.Error(err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.Success("login successful", models.AuthResponse{
		Token: token,
		User: gin.H{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
		},
	}))
}

// Logout godoc
// @Summary      Logout
// @Description  Invalidasi session JWT yang sedang aktif
// @Tags         Auth
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  models.SwaggerLogoutResponse
// @Failure      401  {object}  models.ErrorResponse
// @Failure      500  {object}  models.ErrorResponse
// @Router       /auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	sessionID, exists := c.Get("session_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.Error("unauthorized"))
		return
	}

	if err := h.authService.Logout(c.Request.Context(), sessionID.(uint)); err != nil {
		c.JSON(http.StatusInternalServerError, models.Error("failed to logout"))
		return
	}

	c.JSON(http.StatusOK, models.Success("logout successful", nil))
}
