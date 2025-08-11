
package controllers

import (
	"net/http"
	"time"
	
	"ecommerce/config"
	"ecommerce/models"
	"ecommerce/utils"
	
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type AuthController struct{}

func (a *AuthController) LoginForm(c *gin.Context) {
	c.HTML(http.StatusOK, "auth/login.html", gin.H{
		"title": "Đăng nhập",
	})
}

func (a *AuthController) RegisterForm(c *gin.Context) {
	c.HTML(http.StatusOK, "auth/register.html", gin.H{
		"title": "Đăng ký",
	})
}

func (a *AuthController) Login(c *gin.Context) {
	var loginData struct {
		Email    string `form:"email" binding:"required,email"`
		Password string `form:"password" binding:"required"`
	}
	
	if err := c.ShouldBind(&loginData); err != nil {
		c.HTML(http.StatusBadRequest, "auth/login.html", gin.H{
			"title": "Đăng nhập",
			"error": "Dữ liệu không hợp lệ",
		})
		return
	}
	
	var user models.User
	result := config.DB.Where("email = ? AND is_active = ?", loginData.Email, true).First(&user)
	
	if result.Error != nil {
		c.HTML(http.StatusBadRequest, "auth/login.html", gin.H{
			"title": "Đăng nhập",
			"error": "Email hoặc mật khẩu không đúng",
		})
		return
	}
	
	// Check password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(loginData.Password)); err != nil {
		c.HTML(http.StatusBadRequest, "auth/login.html", gin.H{
			"title": "Đăng nhập",
			"error": "Email hoặc mật khẩu không đúng",
		})
		return
	}
	
	// Generate JWT token
	token, err := utils.GenerateJWT(user.ID, user.Role)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "auth/login.html", gin.H{
			"title": "Đăng nhập",
			"error": "Lỗi hệ thống",
		})
		return
	}
	
	// Set cookie
	c.SetCookie("token", token, 86400*7, "/", "", false, true)
	
	c.Redirect(http.StatusFound, "/")
}

func (a *AuthController) Register(c *gin.Context) {
	var registerData struct {
		Email     string `form:"email" binding:"required,email"`
		Password  string `form:"password" binding:"required,min=6"`
		FirstName string `form:"first_name" binding:"required"`
		LastName  string `form:"last_name" binding:"required"`
		Phone     string `form:"phone"`
	}
	
	if err := c.ShouldBind(&registerData); err != nil {
		c.HTML(http.StatusBadRequest, "auth/register.html", gin.H{
			"title": "Đăng ký",
			"error": "Dữ liệu không hợp lệ",
		})
		return
	}
	
	// Check if email exists
	var existingUser models.User
	if config.DB.Where("email = ?", registerData.Email).First(&existingUser).Error == nil {
		c.HTML(http.StatusBadRequest, "auth/register.html", gin.H{
			"title": "Đăng ký",
			"error": "Email đã được sử dụng",
		})
		return
	}
	
	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(registerData.Password), bcrypt.DefaultCost)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "auth/register.html", gin.H{
			"title": "Đăng ký",
			"error": "Lỗi hệ thống",
		})
		return
	}
	
	// Create user
	user := models.User{
		Email:     registerData.Email,
		Password:  string(hashedPassword),
		FirstName: registerData.FirstName,
		LastName:  registerData.LastName,
		Phone:     registerData.Phone,
		Role:      "customer",
		IsActive:  true,
	}
	
	if err := config.DB.Create(&user).Error; err != nil {
		c.HTML(http.StatusInternalServerError, "auth/register.html", gin.H{
			"title": "Đăng ký",
			"error": "Lỗi hệ thống",
		})
		return
	}
	
	c.Redirect(http.StatusFound, "/auth/login?registered=true")
}

func (a *AuthController) Logout(c *gin.Context) {
	c.SetCookie("token", "", -1, "/", "", false, true)
	c.Redirect(http.StatusFound, "/")
}
