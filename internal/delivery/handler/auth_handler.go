package handler

import(
	"net/http"

	"task/utils"
	"task/internal/usecase"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct{
	usecase *usecase.AuthUsecase
}

func NewAuthHandler(u *usecase.AuthUsecase)*AuthHandler{
	return &AuthHandler{usecase: u}
}

type LoginRequest struct{
	Name string `json:"name"`
	Password string `json:"password"`
}

func (h *AuthHandler) Login(c *gin.Context){
	var req LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.usecase.Login(req.Name, req.Password)

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	token, err := utils.GenerateToken(user.Name, user.Role)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "token error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": token,
	})
}

func (h *AuthHandler) Dashboard(c *gin.Context) {

	role := c.GetString("role")

	switch role {

	case "admin":
		c.JSON(200, gin.H{
			"message": "Welcome Admin! Redirect to /admin-dashboard",
		})

	case "manager":
		c.JSON(200, gin.H{
			"message": "Welcome Manager! Redirect to /manager-dashboard",
		})

	case "user":
		c.JSON(200, gin.H{
			"message": "Welcome User! Redirect to /user-dashboard",
		})

	default:
		c.JSON(403, gin.H{"error": "unauthorized role"})
	}
}