// config/config.go
package config

import (
	"fmt"
	"log"
	"time"

	"github.com/spf13/viper"
)

type AppConfig struct {
	DBHost          string        `mapstructure:"DB_HOST"`
	DBPort          int           `mapstructure:"DB_PORT"`
	DBUser          string        `mapstructure:"DB_USER"`
	DBPassword      string        `mapstructure:"DB_PASSWORD"`
	DBName          string        `mapstructure:"DB_NAME"`
	SessionName     string        `mapstructure:"SESSION_NAME"`
	SessionSecret   string        `mapstructure:"SESSION_SECRET"`
	JWTSecret       string        `mapstructure:"JWT_SECRET"`
	UploadPath      string        `mapstructure:"UPLOAD_PATH"`
	MaxUploadSize   int64         `mapstructure:"MAX_UPLOAD_SIZE"`
	SMTPHost        string        `mapstructure:"SMTP_HOST"`
	SMTPPort        int           `mapstructure:"SMTP_PORT"`
	SMTPUser        string        `mapstructure:"SMTP_USER"`
	SMTPPASSWORD    string        `mapstructure:"SMTP_PASSWORD"`
	VnPayTmnCode    string        `mapstructure:"VNPAY_TMN_CODE"`
	VnPayHashSecret string        `mapstructure:"VNPAY_HASH_SECRET"`
	AppTimeout      time.Duration `mapstructure:"APP_TIMEOUT"`
	// Invoice configuration
	CompanyName    string  `mapstructure:"COMPANY_NAME"`
	CompanyAddress string  `mapstructure:"COMPANY_ADDRESS"`
	CompanyPhone   string  `mapstructure:"COMPANY_PHONE"`
	CompanyEmail   string  `mapstructure:"COMPANY_EMAIL"`
	CompanyLogo    string  `mapstructure:"COMPANY_LOGO"`
	TaxRate        float64 `mapstructure:"TAX_RATE"`
}

var C AppConfig

func LoadConfig() {
	viper.SetConfigFile(".env")

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	viper.AutomaticEnv() // load biến ENV của hệ thống

	if err := viper.Unmarshal(&C); err != nil {
		log.Fatalf("Unable to decode config: %v", err)
	}

	fmt.Println("Config loaded:", C)

}
