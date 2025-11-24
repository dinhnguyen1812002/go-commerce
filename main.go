package main

import (
	"log"
	"os"
	"strings"

	"ecommerce/config"
	"ecommerce/models"
	"ecommerce/routes"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/sessions"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Connect to database
	config.ConnectDB()

	// Run migrations
	models.Migrate()

	r := gin.Default()

	// Setup session store (cookie-based)
	sessionSecret := os.Getenv("SESSION_SECRET")
	if sessionSecret == "" {
		log.Println("[WARN] SESSION_SECRET is not set. Using a default insecure secret - DO NOT USE IN PRODUCTION")
		sessionSecret = "24037ca6bf39c6c00023593b1342d6e25d0ab574d411fe8577a29b46ce94d9f5"
	}
	store := sessions.NewCookieStore([]byte(sessionSecret))

	appEnv := strings.ToLower(os.Getenv("APP_ENV"))
	isProd := appEnv == "prod" || appEnv == "production"

	// Session cookie name
	sessionName := os.Getenv("SESSION_NAME")
	if sessionName == "" {
		sessionName = "ecommerce_session"
	}

	// Configure cookie options
	store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 7, // 7 days
		HttpOnly: true,
		Secure:   isProd, // true in production (HTTPS)
		SameSite: 2,      // Lax
	}

	// Middleware to set session in context
	r.Use(func(c *gin.Context) {
		session, _ := store.Get(c.Request, sessionName)
		c.Set("session", session)
		c.Next()
	})

	// HTTPS enforcement (redirect to HTTPS in production)
	// In production, uncomment the following:
	// r.Use(func(c *gin.Context) {
	//     if c.Request.Header.Get("X-Forwarded-Proto") != "https" {
	//         c.Redirect(301, "https://"+c.Request.Host+c.Request.RequestURI)
	//         c.Abort()
	//         return
	//     }
	//     c.Next()
	// })

	// Set template functions before loading templates
	r.SetFuncMap(routes.GetTemplateFunctions())

	// Load HTML templates
	log.Println("Loading HTML templates...")
	r.LoadHTMLGlob("templates/**/*.html")

	log.Println("Templates loaded successfully")

	// Setup routes
	routes.SetupRoutes(r)

	// Static files
	r.Static("/static", "./static")
	r.Static("/uploads", "./uploads")

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "9000"
	}

	log.Printf("Server starting on port %s", port)
	if err := r.Run("0.0.0.0:" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
