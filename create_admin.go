package main


// func main() {
// 	// Load config
// 	config.LoadConfig()

// 	// Connect to database
// 	config.ConnectDB()

// 	// Admin credentials
// 	email := "admin@example.com"
// 	password := "admin123"

// 	// Check if admin already exists
// 	var existingUser models.User
// 	result := config.DB.Where("email = ?", email).First(&existingUser)

// 	if result.Error == nil {
// 		// User exists, update to admin
// 		existingUser.Role = "admin"
// 		existingUser.IsActive = true
// 		if err := config.DB.Save(&existingUser).Error; err != nil {
// 			log.Fatal("Failed to update user to admin:", err)
// 		}
// 		fmt.Printf("✓ User %s updated to admin role\n", email)
// 		fmt.Printf("  ID: %d\n", existingUser.ID)
// 		fmt.Printf("  Name: %s %s\n", existingUser.FirstName, existingUser.LastName)
// 		return
// 	}

// 	// Hash password
// 	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
// 	if err != nil {
// 		log.Fatal("Failed to hash password:", err)
// 	}

// 	// Create new admin user
// 	admin := models.User{
// 		Email:     email,
// 		Password:  string(hashedPassword),
// 		FirstName: "Admin",
// 		LastName:  "System",
// 		Phone:     "0909999999",
// 		Role:      "admin",
// 		IsActive:  true,
// 	}

// 	if err := config.DB.Create(&admin).Error; err != nil {
// 		log.Fatal("Failed to create admin user:", err)
// 	}

// 	fmt.Println("✓ Admin user created successfully!")
// 	fmt.Printf("  Email: %s\n", email)
// 	fmt.Printf("  Password: %s\n", password)
// 	fmt.Printf("  ID: %d\n", admin.ID)
// 	fmt.Println("\nYou can now login with these credentials.")
// }
