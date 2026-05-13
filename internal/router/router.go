package router

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/vippro67/novel-vip-backend-go/internal/handler"
	"github.com/vippro67/novel-vip-backend-go/internal/middleware"
)

// Setup registers all routes on the Gin engine.
func Setup(
	engine *gin.Engine,
	rdb *redis.Client,
	allowedOrigins string,
	authH *handler.AuthHandler,
	adminDashboardH *handler.AdminDashboardHandler,
	novelH *handler.NovelHandler,
	chapterH *handler.ChapterHandler,
	favoriteH *handler.FavoriteHandler,
	ratingH *handler.RatingHandler,
	userH *handler.UserHandler,
	notificationH *handler.NotificationHandler,
	readerSettingsH *handler.ReaderSettingsHandler,
	readingHistoryH *handler.ReadingHistoryHandler,
) {
	origins := strings.Split(allowedOrigins, ",")

	// Global middleware
	engine.Use(middleware.CORS(origins))
	engine.Use(middleware.Logger())
	engine.Use(middleware.RateLimit(rdb))
	engine.Use(middleware.JWTAuth())
	engine.Use(gin.Recovery())

	// Health check
	engine.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := engine.Group("/api")

	// ── Auth ────────────────────────────────────────────────────────────────────
	auth := api.Group("/auth")
	{
		auth.POST("/signin", authH.Signin)
		auth.POST("/signup", authH.Signup)
		auth.GET("/verify-email", authH.VerifyEmail)
		auth.POST("/refresh", authH.Refresh)
		auth.POST("/signout", authH.Signout)
		auth.POST("/google/verify", authH.GoogleVerify)
		auth.POST("/google", authH.GoogleLogin)
		auth.POST("/change-password", middleware.RequireAuth(), authH.ChangePassword)
	}

	admin := api.Group("/admin", middleware.RequireAuth(), middleware.RequireRole("ADMIN", "AUTHOR", "MODERATOR"))
	{
		admin.GET("/dashboard/stats", adminDashboardH.GetStats)
	}

	// ── Novels ──────────────────────────────────────────────────────────────────
	novels := api.Group("/novels")
	{
		// Public reads
		novels.GET("", novelH.GetAll)
		novels.GET("/hot", novelH.GetHot)
		novels.GET("/hot/stats", novelH.GetHotStats)
		novels.GET("/top-rated", novelH.GetTopRated)
		novels.GET("/top-rated/stats", novelH.GetTopRatedStats)
		novels.GET("/latest-updates", novelH.GetLatestUpdated)
		novels.GET("/latest-updates/stats", novelH.GetLatestUpdatesStats)
		novels.GET("/search", novelH.Search)
		novels.GET("/suggest", novelH.Suggest)
		novels.GET("/:id", novelH.GetByID)
		novels.GET("/slug/:slug", novelH.GetBySlug)
		novels.GET("/category/:id", novelH.GetByCategory)
		novels.GET("/genre/:id", novelH.GetByGenre)
		novels.GET("/tag/:id", novelH.GetByTag)
		novels.GET("/status/:status", novelH.GetByStatus)
		novels.GET("/:id/chapters", novelH.GetChapters)

		// Authenticated writes (AUTHOR or ADMIN)
		authorAdmin := novels.Group("", middleware.RequireAuth(), middleware.RequireRole("AUTHOR", "ADMIN"))
		{
			authorAdmin.POST("", novelH.Create)
			authorAdmin.PUT("/:id", novelH.Update)
			authorAdmin.PUT("/:id/cover", novelH.UpdateCover)
			authorAdmin.DELETE("/:id", novelH.Delete)
			authorAdmin.POST("/import-epub", novelH.ImportEpub)
			authorAdmin.POST("/:id/import-epub", novelH.AddChaptersFromEpub)
		}

		// Any authenticated user
		novels.PUT("/:id/rating", middleware.RequireAuth(), novelH.UpdateRating)
	}

	// ── Chapters ────────────────────────────────────────────────────────────────
	chapters := api.Group("/chapters")
	{
		chapters.GET("/:id", chapterH.GetByID)
		chapters.GET("/novel/:novelId", chapterH.GetByNovelID)
		chapters.GET("/novel/:novelId/number/:number", chapterH.GetByNumber)
		chapters.GET("/novel/slug/:slug/chapter/:chapterNumber", chapterH.GetByNumberSlug)
		chapters.GET("/:id/json-metadata", chapterH.GetJsonMetadata)
		chapters.GET("/:id/audio-metadata", chapterH.GetAudioMetadata)

		// Any authenticated user
		chapters.GET("/:id/audio", middleware.RequireAuth(), chapterH.CreateChapterAudio)
		chapters.POST("/novel/:novelId/chapter/:chapterNumber/unlock", middleware.RequireAuth(), chapterH.UnlockChapter)

		authorAdmin := chapters.Group("", middleware.RequireAuth(), middleware.RequireRole("AUTHOR", "ADMIN"))
		{
			authorAdmin.POST("", chapterH.Create)
			authorAdmin.PUT("/:id/info", chapterH.UpdateInfo)
			authorAdmin.PUT("/:id/content", chapterH.UpdateContent)
			authorAdmin.DELETE("/:id", chapterH.Delete)
			authorAdmin.POST("/upload", chapterH.UploadOne)
			authorAdmin.POST("/upload/batch", chapterH.UploadBatch)
			authorAdmin.POST("/novel/:novelId/reindex", chapterH.ReindexChapterNumbers)
		}
	}

	// ── Favorites ───────────────────────────────────────────────────────────────
	favorites := api.Group("/favorites")
	{
		favorites.GET("", middleware.RequireAuth(), favoriteH.GetUserFavorites)
		favorites.POST("/:novelId", middleware.RequireAuth(), favoriteH.AddToFavorites)
		favorites.DELETE("/:novelId", middleware.RequireAuth(), favoriteH.RemoveFromFavorites)
		favorites.GET("/:novelId/status", middleware.RequireAuth(), favoriteH.CheckFavoriteStatus)
		favorites.GET("/:novelId/count", favoriteH.GetFavoriteCount)
	}

	// ── Ratings ─────────────────────────────────────────────────────────────────
	ratings := api.Group("/ratings")
	{
		ratings.GET("/novel/:novelId", ratingH.GetNovelRatings)
		ratings.POST("/novel/:novelId", middleware.RequireAuth(), ratingH.RateNovel)
		ratings.GET("/novel/:novelId/user", middleware.RequireAuth(), ratingH.GetUserRating)
		ratings.DELETE("/novel/:novelId", middleware.RequireAuth(), ratingH.DeleteRating)
		ratings.GET("/novel/:novelId/stats", ratingH.GetRatingStats)
		ratings.GET("/novel/:novelId/summary", ratingH.GetRatingSummary)
		ratings.PUT("/:id", middleware.RequireAuth(), ratingH.UpdateRating)
		ratings.GET("/user/:userId", ratingH.GetUserRatings)
		ratings.GET("/novel/:novelId/user/:userId", ratingH.GetUserNovelRating)
		ratings.GET("/novel/:novelId/distribution", ratingH.GetRatingDistribution)
	}

	// ── Users ───────────────────────────────────────────────────────────────────
	users := api.Group("/users")
	{
		// Authenticated user routes
		users.GET("/profile", middleware.RequireAuth(), userH.GetUserProfile)
		users.PUT("/profile", middleware.RequireAuth(), userH.UpdateUserProfile)
		users.PUT("/change-password", middleware.RequireAuth(), userH.ChangePassword)

		// Admin routes
		adminUsers := users.Group("", middleware.RequireAuth(), middleware.RequireRole("ADMIN"))
		{
			adminUsers.GET("", userH.GetAllUsers)
			adminUsers.GET("/search", userH.SearchUsers)
			adminUsers.GET("/:id", userH.GetUserById)
			adminUsers.PUT("/:id/roles", userH.UpdateUserRoles)
			adminUsers.DELETE("/:id", userH.DeleteUser)
		}
	}

	// ── Notifications ───────────────────────────────────────────────────────────
	notifications := api.Group("/notifications", middleware.RequireAuth())
	{
		notifications.POST("", middleware.RequireRole("ADMIN"), notificationH.Create)
		notifications.GET("/user/:userId", notificationH.GetUserNotificationsByPath)
		notifications.PUT("/:notificationId/read", notificationH.MarkAsRead)
		notifications.PUT("/user/:userId/read-all", notificationH.MarkAllAsReadByPath)
		notifications.GET("/user/:userId/unread-count", notificationH.GetUnreadCountByPath)
		notifications.DELETE("/:notificationId", notificationH.DeleteNotification)
		notifications.DELETE("/user/:userId", notificationH.DeleteAllUserNotificationsByPath)

		// Self routes
		notifications.GET("", notificationH.GetUserNotifications)
		notifications.GET("/unread-count", notificationH.GetUnreadCount)
		notifications.PUT("/read-all", notificationH.MarkAllAsRead)
		notifications.DELETE("/all", notificationH.DeleteAllNotifications)

		// SSE stream
		notifications.GET("/stream", notificationH.StreamNotifications)
		notifications.GET("/connections/stats", notificationH.GetConnectionStats)
	}

	// ── Reader Settings ──────────────────────────────────────────────────────────
	readerSettings := api.Group("/reader-settings", middleware.RequireAuth())
	{
		readerSettings.GET("", readerSettingsH.GetUserSettings)
		readerSettings.PUT("", readerSettingsH.UpdateSettings)
		readerSettings.POST("/reset", readerSettingsH.ResetSettings)

		// Unauthenticated or authenticated routes
		readerSettings.GET("/fonts", readerSettingsH.GetFontOptions)
		readerSettings.GET("/themes", readerSettingsH.GetThemeOptions)

		readerSettings.PUT("/theme/:themeId", readerSettingsH.ApplyTheme)
	}

	// ── Reading History ──────────────────────────────────────────────────────────
	readingHistory := api.Group("/reading-history", middleware.RequireAuth())
	{
		readingHistory.GET("", readingHistoryH.GetReadingHistory)
		readingHistory.GET("/novel/:novelId", readingHistoryH.GetNovelReadingHistory)
		readingHistory.POST("/novel/:novelId", readingHistoryH.UpdateReadingProgress)
		readingHistory.GET("/novel/:novelId/last-read", readingHistoryH.GetLastReadChapter)
		readingHistory.DELETE("/:id", readingHistoryH.DeleteReadingHistory)
		readingHistory.DELETE("/clear", readingHistoryH.ClearReadingHistory)
		readingHistory.GET("/stats", readingHistoryH.GetReadingStats)
	}
}
