package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/vippro67/novel-vip-backend-go/internal/cache"
	"github.com/vippro67/novel-vip-backend-go/internal/config"
	"github.com/vippro67/novel-vip-backend-go/internal/handler"
	"github.com/vippro67/novel-vip-backend-go/internal/repository"
	"github.com/vippro67/novel-vip-backend-go/internal/router"
	"github.com/vippro67/novel-vip-backend-go/internal/service"
	"github.com/vippro67/novel-vip-backend-go/internal/storage"
	"github.com/vippro67/novel-vip-backend-go/internal/util"
)

func main() {
	// ── Config ──────────────────────────────────────────────────────────────────
	cfg := config.Load()

	// ── Database ─────────────────────────────────────────────────────────────────
	db := config.ConnectDatabase(cfg)
	config.RunMigrations(db)

	// ── Redis ────────────────────────────────────────────────────────────────────
	rdb := config.ConnectRedis(cfg)
	redisCache := cache.NewRedisCache(rdb)

	// ── Storage provider ─────────────────────────────────────────────────────────
	var store storage.Provider
	switch cfg.Storage.MediaProvider {
	case "cloudinary":
		p, err := storage.NewCloudinaryProvider(
			cfg.Storage.CloudinaryName,
			cfg.Storage.CloudinaryKey,
			cfg.Storage.CloudinarySecret,
		)
		if err != nil {
			log.Printf("[storage] Cloudinary init failed: %v — using noop storage", err)
			store = storage.NewNoopProvider()
		} else {
			store = p
		}
	case "s3":
		p, err := storage.NewS3Provider(
			cfg.Storage.AWSS3Region,
			cfg.Storage.AWSS3AccessKey,
			cfg.Storage.AWSS3SecretKey,
			cfg.Storage.AWSS3Endpoint,
			cfg.Storage.AWSS3Bucket,
		)
		if err != nil {
			log.Printf("[storage] S3 init failed: %v — using noop storage", err)
			store = storage.NewNoopProvider()
		} else {
			store = p
		}
	default:
		log.Printf("[storage] Unknown media provider '%s' — using noop storage", cfg.Storage.MediaProvider)
		store = storage.NewNoopProvider()
	}

	// ── Repositories ─────────────────────────────────────────────────────────────
	userRepo := repository.NewUserRepository(db)
	roleRepo := repository.NewRoleRepository(db)
	refreshTokenRepo := repository.NewRefreshTokenRepository(db)
	systemJobRepo := repository.NewSystemJobRepository(db)
	novelRepo := repository.NewNovelRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	genreRepo := repository.NewGenreRepository(db)
	tagRepo := repository.NewTagRepository(db)
	chapterRepo := repository.NewChapterRepository(db)
	fileRepo := repository.NewFileMetadataRepository(db)
	chapterUnlockRepo := repository.NewChapterUnlockRepository(db)
	favRepo := repository.NewFavoriteRepository(db)
	ratingRepo := repository.NewRatingRepository(db)
	commentRepo := repository.NewCommentRepository(db)
	notificationRepo := repository.NewNotificationRepository(db)
	readerSettingsRepo := repository.NewReaderSettingsRepository(db)
	readingHistoryRepo := repository.NewReadingHistoryRepository(db)
	// ── JWT utility ───────────────────────────────────────────────────────────────
	jwtUtil := util.NewJWTUtil(cfg.JWT.Secret, cfg.JWT.ExpirationMs)

	// ── Services ──────────────────────────────────────────────────────────────────
	authSvc := service.NewAuthService(userRepo, roleRepo, refreshTokenRepo, systemJobRepo, jwtUtil, cfg, redisCache)
	chapterSvc := service.NewChapterService(chapterRepo, novelRepo, fileRepo, chapterUnlockRepo, userRepo, systemJobRepo, store, redisCache)
	novelSvc := service.NewNovelService(novelRepo, categoryRepo, genreRepo, tagRepo, chapterRepo, fileRepo, store, redisCache)
	notificationSvc := service.NewNotificationService(notificationRepo, redisCache)
	readerSettingsSvc := service.NewReaderSettingsService(readerSettingsRepo, redisCache)
	favSvc := service.NewFavoriteService(favRepo, novelRepo, redisCache)
	ratingSvc := service.NewRatingService(ratingRepo, novelRepo, userRepo, redisCache)
	adminDashboardSvc := service.NewAdminDashboardService(userRepo, novelRepo, chapterRepo, ratingRepo, commentRepo)
	userSvc := service.NewUserService(userRepo, roleRepo, redisCache)
	readingHistorySvc := service.NewReadingHistoryService(readingHistoryRepo, novelRepo, chapterRepo, userRepo, redisCache)

	// ── Handlers ──────────────────────────────────────────────────────────────────
	authH := handler.NewAuthHandler(authSvc)
	novelH := handler.NewNovelHandler(novelSvc, chapterSvc)
	chapterH := handler.NewChapterHandler(chapterSvc)
	notificationH := handler.NewNotificationHandler(notificationSvc)
	readerSettingsH := handler.NewReaderSettingsHandler(readerSettingsSvc)
	favH := handler.NewFavoriteHandler(favSvc)
	ratingH := handler.NewRatingHandler(ratingSvc)
	adminDashboardH := handler.NewAdminDashboardHandler(adminDashboardSvc)
	userH := handler.NewUserHandler(userSvc, authSvc)
	readingHistoryH := handler.NewReadingHistoryHandler(readingHistorySvc)

	// ── Gin engine ────────────────────────────────────────────────────────────────
	if cfg.Server.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	engine := gin.New()

	router.Setup(engine, rdb,
		cfg.Server.AllowedOrigins,
		authH, adminDashboardH, novelH, chapterH, favH, ratingH, userH, notificationH, readerSettingsH, readingHistoryH,
	)

	addr := ":" + cfg.Server.Port
	log.Printf("[server] Starting novel-vip-backend-go on %s (env=%s)", addr, cfg.Server.Environment)
	if err := engine.Run(addr); err != nil {
		log.Fatalf("[server] Failed to start: %v", err)
	}
}
