package config

import (
	"log"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Redis    RedisConfig
	JWT      JWTConfig
	RabbitMQ RabbitMQConfig
	SMTP     SMTPConfig
	Google   GoogleConfig
	Storage  StorageConfig
	App      AppConfig
}

type ServerConfig struct {
	Port           string
	Environment    string
	AllowedOrigins string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	Name     string
	User     string
	Password string
	SSL      bool
}

type RedisConfig struct {
	Host     string
	Port     string
	Username string
	Password string
	SSL      bool
}

type JWTConfig struct {
	Secret                 string
	ExpirationMs           int64
	RefreshExpirationMs    int64
	EmailVerificationHours int64
}

type RabbitMQConfig struct {
	URL string
}

type SMTPConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

type GoogleConfig struct {
	ClientID string
}

type StorageConfig struct {
	MediaProvider    string
	CloudinaryName   string
	CloudinaryKey    string
	CloudinarySecret string
	AWSS3Region      string
	AWSS3AccessKey   string
	AWSS3SecretKey   string
	AWSS3Endpoint    string
	AWSS3Bucket      string
}

type AppConfig struct {
	TTSProvider string
	ElevenLabs  ElevenLabsConfig
}

type ElevenLabsConfig struct {
	APIKey  string
	VoiceID string
	ModelID string
	BaseURL string
}

var AppCfg *Config

func Load() *Config {
	if err := godotenv.Load("../../.env"); err != nil {
		log.Println("[config] No .env file found, using environment variables")
	}

	smtpPort, _ := strconv.Atoi(getEnv("SMTP_PORT", "587"))
	jwtExpMs, _ := strconv.ParseInt(getEnv("JWT_EXPIRATION_MS", "900000"), 10, 64)
	jwtRefreshMs, _ := strconv.ParseInt(getEnv("JWT_REFRESH_EXPIRATION_MS", "864000000"), 10, 64)
	emailVerifHours, _ := strconv.ParseInt(getEnv("EMAIL_VERIFICATION_EXPIRATION_HOURS", "24"), 10, 64)
	redisSSL, _ := strconv.ParseBool(getEnv("REDIS_SSL", "false"))

	cfg := &Config{
		Server: ServerConfig{
			Port:           getEnv("SERVER_PORT", "8081"),
			Environment:    getEnv("SERVER_ENVIRONMENT", "development"),
			AllowedOrigins: getEnv("FRONTEND_ALLOWED_ORIGINS", "http://localhost:3000"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			Name:     getEnv("DB_NAME", "novel_vip"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", ""),
			SSL:      true,
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnv("REDIS_PORT", "6379"),
			Username: getEnv("REDIS_USERNAME", ""),
			Password: getEnv("REDIS_PASSWORD", ""),
			SSL:      redisSSL,
		},
		JWT: JWTConfig{
			Secret:                 getEnv("JWT_SECRET", "change-me"),
			ExpirationMs:           jwtExpMs,
			RefreshExpirationMs:    jwtRefreshMs,
			EmailVerificationHours: emailVerifHours,
		},
		RabbitMQ: RabbitMQConfig{
			URL: buildRabbitMQURL(),
		},
		SMTP: SMTPConfig{
			Host:     getEnv("SMTP_HOST", "smtp.gmail.com"),
			Port:     smtpPort,
			Username: getEnv("SMTP_USERNAME", ""),
			Password: getEnv("SMTP_PASSWORD", ""),
			From:     getEnv("SMTP_FROM", "noreply@novel-vip.com"),
		},
		Google: GoogleConfig{
			ClientID: getEnv("GOOGLE_CLIENT_ID", ""),
		},
		Storage: StorageConfig{
			MediaProvider:    getEnv("APP_MEDIA_PROVIDER", "cloudinary"),
			CloudinaryName:   getEnv("CLOUDINARY_CLOUD_NAME", ""),
			CloudinaryKey:    getEnv("CLOUDINARY_API_KEY", ""),
			CloudinarySecret: getEnv("CLOUDINARY_API_SECRET", ""),
			AWSS3Region:      getEnv("AWS_REGION", ""),
			AWSS3AccessKey:   getEnv("AWS_S3_ACCESS_KEY", ""),
			AWSS3SecretKey:   getEnv("AWS_S3_SECRET_KEY", ""),
			AWSS3Endpoint:    getEnv("AWS_S3_ENDPOINT", ""),
			AWSS3Bucket:      getEnv("AWS_S3_BUCKET", ""),
		},
		App: AppConfig{
			TTSProvider: getEnv("APP_TTS_PROVIDER", "elevenlabs"),
			ElevenLabs: ElevenLabsConfig{
				APIKey:  getEnv("ELEVENLABS_API_KEY", ""),
				VoiceID: getEnv("ELEVENLABS_VOICE_ID", ""),
				ModelID: getEnv("ELEVENLABS_MODEL_ID", ""),
				BaseURL: getEnv("ELEVENLABS_BASE_URL", "https://api.elevenlabs.io"),
			},
		},
	}

	AppCfg = cfg
	return cfg
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return fallback
}

func buildRabbitMQURL() string {
	if raw := getEnv("RABBITMQ_URL", ""); raw != "" {
		return raw
	}

	host := getEnv("SPRING_WEBSOCKET_RELAY_HOST", "localhost")
	port := getEnv("SPRING_WEBSOCKET_RELAY_PORT", "5672")
	username := getEnv("SPRING_WEBSOCKET_RELAY_USERNAME", "guest")
	password := getEnv("SPRING_WEBSOCKET_RELAY_PASSWORD", "guest")
	vhost := strings.TrimPrefix(getEnv("SPRING_WEBSOCKET_RELAY_VHOST", "/"), "/")
	useSSL, _ := strconv.ParseBool(getEnv("SPRING_WEBSOCKET_RELAY_SSL", "false"))

	scheme := "amqp"
	if useSSL {
		scheme = "amqps"
	}

	u := &url.URL{
		Scheme: scheme,
		Host:   net.JoinHostPort(host, port),
		Path:   "/" + vhost,
		User:   url.UserPassword(username, password),
	}

	return u.String()
}
