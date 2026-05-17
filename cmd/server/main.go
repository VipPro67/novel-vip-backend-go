package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/vippro67/novel-vip-backend-go/internal/cache"
	"github.com/vippro67/novel-vip-backend-go/internal/config"
	"github.com/vippro67/novel-vip-backend-go/internal/handler"
	"github.com/vippro67/novel-vip-backend-go/internal/messaging"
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
	chapterAudioPublisher := messaging.NewRabbitMQPublisher(cfg.RabbitMQ.URL)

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
	bookmarkRepo := repository.NewBookmarkRepository(db)
	ratingRepo := repository.NewRatingRepository(db)
	reviewRepo := repository.NewReviewRepository(db)
	commentRepo := repository.NewCommentRepository(db)
	notificationRepo := repository.NewNotificationRepository(db)
	readerSettingsRepo := repository.NewReaderSettingsRepository(db)
	readingHistoryRepo := repository.NewReadingHistoryRepository(db)
	featureRequestRepo := repository.NewFeatureRequestRepository(db)
	groupRepo := repository.NewGroupRepository(db)
	groupMemberRepo := repository.NewGroupMemberRepository(db)
	messageRepo := repository.NewMessageRepository(db)
	novelSourceRepo := repository.NewNovelSourceRepository(db)
	reportRepo := repository.NewReportRepository(db)
	correctionRepo := repository.NewCorrectionRequestRepository(db)
	roleApprovalRepo := repository.NewRoleApprovalRequestRepository(db)
	videoSeriesRepo := repository.NewVideoSeriesRepository(db)
	videoRepo := repository.NewVideoRepository(db)
	// ── JWT utility ───────────────────────────────────────────────────────────────
	jwtUtil := util.NewJWTUtil(cfg.JWT.Secret, cfg.JWT.ExpirationMs)

	// ── Services ──────────────────────────────────────────────────────────────────
	authSvc := service.NewAuthService(userRepo, roleRepo, refreshTokenRepo, systemJobRepo, jwtUtil, cfg, redisCache)
	chapterSvc := service.NewChapterService(chapterRepo, novelRepo, fileRepo, chapterUnlockRepo, userRepo, systemJobRepo, chapterAudioPublisher, store, redisCache)
	novelSvc := service.NewNovelService(novelRepo, categoryRepo, genreRepo, tagRepo, chapterRepo, fileRepo, store, redisCache)
	novelManagementSvc := service.NewNovelManagementService(categoryRepo, genreRepo, tagRepo)
	notificationSvc := service.NewNotificationService(notificationRepo, redisCache)
	readerSettingsSvc := service.NewReaderSettingsService(readerSettingsRepo, redisCache)
	favSvc := service.NewFavoriteService(favRepo, novelRepo, redisCache)
	bookmarkSvc := service.NewBookmarkService(bookmarkRepo, userRepo, novelRepo, chapterRepo)
	ratingSvc := service.NewRatingService(ratingRepo, novelRepo, userRepo, redisCache)
	commentSvc := service.NewCommentService(commentRepo, novelRepo, chapterRepo, userRepo, notificationSvc)
	reviewSvc := service.NewReviewService(reviewRepo, novelRepo, userRepo)
	reportSvc := service.NewReportService(reportRepo, novelRepo, chapterRepo, commentRepo, userRepo)
	correctionSvc := service.NewCorrectionRequestService(correctionRepo, userRepo, novelRepo, chapterRepo, fileRepo, store)
	featureRequestSvc := service.NewFeatureRequestService(featureRequestRepo, userRepo)
	roleApprovalSvc := service.NewRoleApprovalService(roleApprovalRepo, userRepo, roleRepo)
	groupSvc := service.NewGroupService(groupRepo, groupMemberRepo, userRepo)
	messageSvc := service.NewMessageService(messageRepo, groupMemberRepo, userRepo, groupRepo)
	fileSvc := service.NewFileService(fileRepo, store)
	novelSourceSvc := service.NewNovelSourceService(novelSourceRepo, novelRepo)
	videoSeriesSvc := service.NewVideoSeriesService(videoSeriesRepo)
	videoSvc := service.NewVideoService(videoRepo, videoSeriesRepo)
	recommendationSvc := service.NewRecommendationService(novelRepo, ratingRepo, readingHistoryRepo)
	gamificationSvc := service.NewGamificationService(db, userRepo)
	adminDashboardSvc := service.NewAdminDashboardService(userRepo, novelRepo, chapterRepo, ratingRepo, commentRepo)
	userSvc := service.NewUserService(userRepo, roleRepo, redisCache)
	readingHistorySvc := service.NewReadingHistoryService(readingHistoryRepo, novelRepo, chapterRepo, userRepo, redisCache)

	// ── Handlers ──────────────────────────────────────────────────────────────────
	authH := handler.NewAuthHandler(authSvc)
	novelH := handler.NewNovelHandler(novelSvc, chapterSvc, commentSvc)
	novelManagementH := handler.NewNovelManagementHandler(novelManagementSvc)
	chapterH := handler.NewChapterHandler(chapterSvc)
	notificationH := handler.NewNotificationHandler(notificationSvc, redisCache)
	readerSettingsH := handler.NewReaderSettingsHandler(readerSettingsSvc)
	favH := handler.NewFavoriteHandler(favSvc)
	bookmarkH := handler.NewBookmarkHandler(bookmarkSvc)
	ratingH := handler.NewRatingHandler(ratingSvc)
	commentH := handler.NewCommentHandler(commentSvc)
	adminDashboardH := handler.NewAdminDashboardHandler(adminDashboardSvc)
	userH := handler.NewUserHandler(userSvc, authSvc)
	readingHistoryH := handler.NewReadingHistoryHandler(readingHistorySvc)
	featureRequestH := handler.NewFeatureRequestHandler(featureRequestSvc)
	reviewH := handler.NewReviewHandler(reviewSvc)
	reportH := handler.NewReportHandler(reportSvc)
	correctionH := handler.NewCorrectionRequestHandler(correctionSvc)
	roleApprovalH := handler.NewRoleApprovalHandler(roleApprovalSvc)
	groupH := handler.NewGroupHandler(groupSvc)
	messageH := handler.NewMessageHandler(messageSvc)
	fileH := handler.NewFileHandler(fileSvc)
	novelSourceH := handler.NewNovelSourceHandler(novelSourceSvc, systemJobRepo)
	videoSeriesH := handler.NewVideoSeriesHandler(videoSeriesSvc)
	videoH := handler.NewVideoHandler(videoSvc)
	recommendationH := handler.NewRecommendationHandler(recommendationSvc)
	gamificationH := handler.NewGamificationHandler(gamificationSvc)

	// ── Gin engine ────────────────────────────────────────────────────────────────
	if cfg.Server.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	engine := gin.New()

	router.Setup(engine, rdb,
		cfg.Server.AllowedOrigins,
		authH, adminDashboardH, novelH, novelManagementH, chapterH, favH, bookmarkH, ratingH, commentH, userH, notificationH, readerSettingsH, readingHistoryH,
		featureRequestH, reviewH, reportH, correctionH, roleApprovalH, groupH, messageH, fileH, novelSourceH, videoSeriesH, videoH, recommendationH, gamificationH,
	)

	addr := ":" + cfg.Server.Port
	log.Printf("[server] Starting novel-vip-backend-go on %s (env=%s)", addr, cfg.Server.Environment)
	if err := engine.Run(addr); err != nil {
		log.Fatalf("[server] Failed to start: %v", err)
	}
}
