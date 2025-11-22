package middleware

import (
	"net/http"

	"ecommerce/utils"

	"github.com/gin-gonic/gin"
)

func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !utils.IsAuthenticated(c) {
			c.Redirect(http.StatusFound, "/auth/login")
			c.Abort()
			return
		}

		// Set userID and userRole in context for backward compatibility
		userID, _ := utils.GetUserID(c)
		userRole, _ := utils.GetUserRole(c)
		c.Set("userID", userID)
		c.Set("user_id", userID) // Also set with underscore for compatibility
		c.Set("userRole", userRole)
		c.Next()
	}
}

func UserData() gin.HandlerFunc {
	return func(c *gin.Context) {
		if utils.IsAuthenticated(c) {
			user, err := utils.GetUser(c)
			if err == nil {
				c.Set("user", *user)
			}
		}
		c.Next()
	}
}

func AdminRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := utils.GetUserRole(c)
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
		role, exists := utils.GetUserRole(c)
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
