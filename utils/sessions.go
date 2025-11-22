package utils

import (
	"ecommerce/config"
	"ecommerce/models"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/sessions"
)

const (
	UserIDKey   = "user_id"
	UserRoleKey = "user_role"
)

// SetUser sets the user ID and role in the session
func SetUser(c *gin.Context, userID uint, role string) {
	session := c.MustGet("session").(*sessions.Session)
	session.Values[UserIDKey] = userID
	session.Values[UserRoleKey] = role
	session.Save(c.Request, c.Writer)
}

// GetUserID retrieves the user ID from the session
func GetUserID(c *gin.Context) (uint, bool) {
	session := c.MustGet("session").(*sessions.Session)
	v := session.Values[UserIDKey]
	if v == nil {
		return 0, false
	}
	switch t := v.(type) {
	case uint:
		return t, true
	case int:
		if t < 0 {
			return 0, false
		}
		return uint(t), true
	case int64:
		if t < 0 {
			return 0, false
		}
		return uint(t), true
	case float64:
		if t < 0 {
			return 0, false
		}
		return uint(t), true
	case string:
		// try parse
		var id uint64
		if _, err := fmt.Sscan(t, &id); err == nil {
			return uint(id), true
		}
		return 0, false
	default:
		return 0, false
	}
}

// GetUserRole retrieves the user role from the session
func GetUserRole(c *gin.Context) (string, bool) {
	session := c.MustGet("session").(*sessions.Session)
	role := session.Values[UserRoleKey]
	if role == nil {
		return "", false
	}
	r, ok := role.(string)
	return r, ok
}

// GetUser retrieves the full user object from the session
func GetUser(c *gin.Context) (*models.User, error) {
	userID, exists := GetUserID(c)
	if !exists {
		return nil, nil
	}

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// ClearSession clears the user session
func ClearSession(c *gin.Context) {
	session := c.MustGet("session").(*sessions.Session)
	session.Values = make(map[interface{}]interface{})
	session.Save(c.Request, c.Writer)
}

// IsAuthenticated checks if a user is authenticated
func IsAuthenticated(c *gin.Context) bool {
	_, exists := GetUserID(c)
	return exists
}

// RequireAuth redirects to login if not authenticated
func RequireAuth(c *gin.Context) {
	if !IsAuthenticated(c) {
		c.Redirect(302, "/auth/login")
		c.Abort()
		return
	}
	c.Next()
}

// RequireRole checks if the user has the required role
func RequireRole(requiredRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := GetUserRole(c)
		if !exists || role != requiredRole {
			c.HTML(403, "errors/403.html", gin.H{
				"title": "Không có quyền truy cập",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

// RequireAdmin requires admin role
func RequireAdmin(c *gin.Context) {
	RequireRole("admin")(c)
}

// RequireStaff requires admin or staff role
func RequireStaff(c *gin.Context) {
	role, exists := GetUserRole(c)
	if !exists || (role != "admin" && role != "staff") {
		c.HTML(403, "errors/403.html", gin.H{
			"title": "Không có quyền truy cập",
		})
		c.Abort()
		return
	}
	c.Next()
}
