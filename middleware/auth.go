package middleware

import (
	"ecommerce/config"
	"ecommerce/models"
	"net/http"

	"ecommerce/utils"

	"github.com/gin-gonic/gin"
)

func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie("token")
		if err != nil {
			c.Redirect(http.StatusFound, "/auth/login")
			c.Abort()
			return
		}

		claims, err := utils.ValidateJWT(token)
		if err != nil {
			c.SetCookie("token", "", -1, "/", "", false, true)
			c.Redirect(http.StatusFound, "/auth/login")
			c.Abort()
			return
		}

		c.Set("userID", claims.UserID)
		c.Set("userRole", claims.Role)
		c.Next()
	}
}

func UserData() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie("token")
		if err == nil {
			claims, err := utils.ValidateJWT(token)
			if err == nil {
				// Get user data from database
				var user models.User
				if err := config.DB.First(&user, claims.UserID).Error; err == nil {
					c.Set("user", user)
				}
			}
		}
		c.Next()
	}
}

func AdminRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("userRole")
		if !exists || role != "admin" {
			c.HTML(http.StatusForbidden, "errors/403.html", gin.H{
				"title": "Không có quyền truy cập",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

func StaffRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("userRole")
		if !exists || (role != "admin" && role != "staff") {
			c.HTML(http.StatusForbidden, "errors/403.html", gin.H{
				"title": "Không có quyền truy cập",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}
