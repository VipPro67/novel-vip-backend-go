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
	novelManagementH *handler.NovelManagementHandler,
	chapterH *handler.ChapterHandler,
	favoriteH *handler.FavoriteHandler,
	bookmarkH *handler.BookmarkHandler,
	ratingH *handler.RatingHandler,
	commentH *handler.CommentHandler,
	userH *handler.UserHandler,
	notificationH *handler.NotificationHandler,
	readerSettingsH *handler.ReaderSettingsHandler,
	readingHistoryH *handler.ReadingHistoryHandler,
	featureRequestH *handler.FeatureRequestHandler,
	reviewH *handler.ReviewHandler,
	reportH *handler.ReportHandler,
	correctionH *handler.CorrectionRequestHandler,
	roleApprovalH *handler.RoleApprovalHandler,
	groupH *handler.GroupHandler,
	messageH *handler.MessageHandler,
	fileH *handler.FileHandler,
	novelSourceH *handler.NovelSourceHandler,
	videoSeriesH *handler.VideoSeriesHandler,
	videoH *handler.VideoHandler,
	recommendationH *handler.RecommendationHandler,
	gamificationH *handler.GamificationHandler,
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
		admin.GET("/stats", adminDashboardH.GetStats)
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
		novels.GET("/categories", novelManagementH.GetAllCategories)
		novels.POST("/categories", novelManagementH.CreateCategory)
		novels.PUT("/categories/:id", novelManagementH.UpdateCategory)
		novels.DELETE("/categories/:id", novelManagementH.DeleteCategory)
		novels.GET("/genres", novelManagementH.GetAllGenres)
		novels.POST("/genres", novelManagementH.CreateGenre)
		novels.PUT("/genres/:id", novelManagementH.UpdateGenre)
		novels.DELETE("/genres/:id", novelManagementH.DeleteGenre)
		novels.GET("/tags", novelManagementH.GetAllTags)
		novels.POST("/tags", novelManagementH.CreateTag)
		novels.PUT("/tags/:id", novelManagementH.UpdateTag)
		novels.DELETE("/tags/:id", novelManagementH.DeleteTag)
		novels.GET("/search", novelH.Search)
		novels.GET("/suggest", novelH.Suggest)
		novels.GET("/:id", novelH.GetByID)
		novels.GET("/slug/:slug", novelH.GetBySlug)
		novels.GET("/category/:id", novelH.GetByCategory)
		novels.GET("/genre/:id", novelH.GetByGenre)
		novels.GET("/tag/:id", novelH.GetByTag)
		novels.GET("/status/:status", novelH.GetByStatus)
		novels.GET("/:id/chapters", novelH.GetChapters)
		novels.GET("/:id/views", novelH.GetViewStats)
		novels.GET("/:id/comments", novelH.GetComments)

		// Authenticated writes (AUTHOR or ADMIN)
		authorAdmin := novels.Group("", middleware.RequireAuth(), middleware.RequireRole("AUTHOR", "ADMIN"))
		{
			authorAdmin.POST("", novelH.Create)
			authorAdmin.PUT("/:id", novelH.Update)
			authorAdmin.PUT("/:id/cover", novelH.UpdateCover)
			authorAdmin.DELETE("/:id", novelH.Delete)
			authorAdmin.POST("/import-epub", novelH.ImportEpub)
			authorAdmin.POST("/:id/import-epub", novelH.AddChaptersFromEpub)
			authorAdmin.POST("/reindex", novelH.ReindexAll)
		}

		// Any authenticated user
		novels.PUT("/:id/rating", middleware.RequireAuth(), novelH.UpdateRating)
	}

	// ── Chapters ────────────────────────────────────────────────────────────────
	chapters := api.Group("/chapters")
	{
		chapters.GET("/:id", chapterH.GetByID)
		chapters.GET("/novel/:novelId", chapterH.GetByNovelID)
		chapters.GET("/novel/:novelId/chapter/:chapterNumber", chapterH.GetByNumber)
		chapters.GET("/novel/:novelId/number/:chapterNumber", chapterH.GetByNumber)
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

	// ── Bookmarks ───────────────────────────────────────────────────────────────
	bookmarks := api.Group("/bookmarks", middleware.RequireAuth())
	{
		bookmarks.GET("", bookmarkH.GetUserBookmarks)
		bookmarks.GET("/novel/:novelId", middleware.RequireRole("ADMIN"), bookmarkH.GetNovelBookmarks)
		bookmarks.POST("", bookmarkH.CreateBookmark)
		bookmarks.PUT("/:id", bookmarkH.UpdateBookmark)
		bookmarks.DELETE("/:id", bookmarkH.DeleteBookmark)
	}

	// ── Comments ────────────────────────────────────────────────────────────────
	comments := api.Group("/comments")
	{
		comments.GET("/novel/:novelId", commentH.GetNovelComments)
		comments.GET("/chapter/:chapterId", middleware.RequireAuth(), commentH.GetChapterComments)
		comments.GET("/user/:userId", middleware.RequireAuth(), commentH.GetUserComments)
		comments.POST("", middleware.RequireAuth(), commentH.AddComment)
		comments.PUT("/:id", middleware.RequireAuth(), commentH.UpdateComment)
		comments.DELETE("/:id", middleware.RequireAuth(), commentH.DeleteComment)
		comments.GET("/:commentId/replies", middleware.RequireAuth(), commentH.GetReplies)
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

	featureRequests := api.Group("/feature-requests")
	{
		featureRequests.POST("", middleware.RequireAuth(), featureRequestH.Create)
		featureRequests.GET("/:id", middleware.RequireAuth(), featureRequestH.GetByID)
		featureRequests.GET("", featureRequestH.GetAll)
		featureRequests.GET("/status/:status", middleware.RequireAuth(), featureRequestH.GetByStatus)
		featureRequests.POST("/:id/vote", middleware.RequireAuth(), featureRequestH.Vote)
		featureRequests.PUT("/:id/status", middleware.RequireAuth(), middleware.RequireRole("ADMIN"), featureRequestH.UpdateStatus)
		featureRequests.DELETE("/:id", middleware.RequireAuth(), featureRequestH.Delete)
	}

	files := api.Group("/files", middleware.RequireAuth())
	{
		files.POST("/upload", fileH.Upload)
		files.POST("/upload/multiple", fileH.UploadMany)
		files.GET("/:id", fileH.Download)
		files.DELETE("/:id", fileH.Delete)
		files.GET("/:id/metadata", fileH.GetMetadata)
		files.PUT("/:id/metadata", fileH.UpdateMetadata)
	}

	gamification := api.Group("/gamification")
	{
		gamification.GET("/profile", middleware.RequireAuth(), gamificationH.GetProfile)
		gamification.POST("/test/add-points", middleware.RequireAuth(), middleware.RequireRole("ADMIN"), gamificationH.AddPoints)
	}

	groups := api.Group("/groups")
	{
		groups.GET("", groupH.GetAll)
		groups.GET("/me", middleware.RequireAuth(), groupH.GetMine)
		groups.GET("/:id/members", groupH.GetMembers)
		groups.POST("/:id/members", middleware.RequireAuth(), groupH.AddMember)
		groups.DELETE("/:id/members/:memberId", middleware.RequireAuth(), groupH.RemoveMember)
		groups.DELETE("/:id/leave", middleware.RequireAuth(), groupH.Leave)
		groups.GET("/:id", groupH.GetByID)
		groups.POST("", middleware.RequireAuth(), groupH.Create)
		groups.PUT("/:id", middleware.RequireAuth(), groupH.Update)
		groups.DELETE("/:id", middleware.RequireAuth(), groupH.Delete)
	}

	messages := api.Group("/messages")
	{
		messages.GET("", middleware.RequireAuth(), middleware.RequireRole("ADMIN"), messageH.GetAll)
		messages.GET("/search", middleware.RequireAuth(), messageH.Search)
		messages.GET("/my-conversations", middleware.RequireAuth(), messageH.GetMyConversations)
		messages.GET("/by-receiver-or-group/:id", middleware.RequireAuth(), messageH.GetByReceiverOrGroup)
		messages.POST("", middleware.RequireAuth(), messageH.Create)
		messages.PUT("/:id", middleware.RequireAuth(), messageH.Update)
		messages.DELETE("/:id", middleware.RequireAuth(), messageH.Delete)
	}

	novelSources := api.Group("/admin/novel-sources", middleware.RequireAuth(), middleware.RequireRole("ADMIN", "AUTHOR"))
	{
		novelSources.POST("", novelSourceH.Create)
		novelSources.PUT("/:id", novelSourceH.Update)
		novelSources.GET("/:id", novelSourceH.GetByID)
		novelSources.GET("/novel/:novelId", novelSourceH.GetByNovelID)
		novelSources.GET("", middleware.RequireRole("ADMIN"), novelSourceH.GetAll)
		novelSources.DELETE("/:id", novelSourceH.Delete)
		novelSources.POST("/:id/sync", novelSourceH.TriggerSync)
		novelSources.POST("/import", novelSourceH.QuickImport)
	}

	recommendations := api.Group("/recommendations")
	{
		recommendations.GET("/personalized", middleware.RequireAuth(), recommendationH.GetPersonalized)
		recommendations.GET("/similar/:novelId", recommendationH.GetSimilar)
		recommendations.GET("/popular", recommendationH.GetPopular)
	}

	reports := api.Group("/reports")
	{
		reports.GET("", middleware.RequireAuth(), middleware.RequireRole("ADMIN"), reportH.GetAll)
		reports.GET("/pending", middleware.RequireAuth(), middleware.RequireRole("ADMIN"), reportH.GetPending)
		reports.GET("/user/:userId", middleware.RequireAuth(), reportH.GetByUser)
		reports.GET("/novel/:novelId", middleware.RequireAuth(), middleware.RequireRole("ADMIN"), reportH.GetByNovel)
		reports.POST("", middleware.RequireAuth(), reportH.Create)
		reports.PUT("/:id", middleware.RequireAuth(), middleware.RequireRole("ADMIN"), reportH.Update)
		reports.GET("/my-reports", middleware.RequireAuth(), reportH.GetMine)
		reports.GET("/:id", middleware.RequireAuth(), reportH.GetByID)
	}

	reviews := api.Group("/reviews")
	{
		reviews.GET("", middleware.RequireAuth(), middleware.RequireRole("ADMIN"), reviewH.GetAll)
		reviews.GET("/novel/:novelId", reviewH.GetByNovel)
		reviews.GET("/user/:userId", reviewH.GetByUser)
		reviews.POST("", middleware.RequireAuth(), reviewH.Create)
		reviews.PUT("/:id", middleware.RequireAuth(), reviewH.Update)
		reviews.DELETE("/:id", middleware.RequireAuth(), reviewH.Delete)
		reviews.GET("/novel/:novelId/summary", reviewH.GetSummary)
	}

	roleApproval := api.Group("/role-approval")
	{
		roleApproval.POST("/request", middleware.RequireAuth(), roleApprovalH.Create)
		roleApproval.POST("/approve/:requestId", middleware.RequireAuth(), middleware.RequireRole("ADMIN"), roleApprovalH.Approve)
		roleApproval.POST("/reject/:requestId", middleware.RequireAuth(), middleware.RequireRole("ADMIN"), roleApprovalH.Reject)
		roleApproval.GET("/pending", middleware.RequireAuth(), middleware.RequireRole("ADMIN"), roleApprovalH.GetPending)
		roleApproval.GET("/my-requests", middleware.RequireAuth(), roleApprovalH.GetMine)
	}

	corrections := api.Group("/corrections")
	{
		corrections.POST("", middleware.RequireAuth(), correctionH.Create)
		corrections.GET("/admin/pending", middleware.RequireAuth(), middleware.RequireRole("ADMIN"), correctionH.GetPending)
		corrections.GET("/admin/by-status/:status", middleware.RequireAuth(), middleware.RequireRole("ADMIN"), correctionH.GetByStatus)
		corrections.GET("/:id", correctionH.GetByID)
		corrections.POST("/admin/:id/approve", middleware.RequireAuth(), middleware.RequireRole("ADMIN"), correctionH.Approve)
		corrections.POST("/admin/:id/reject", middleware.RequireAuth(), middleware.RequireRole("ADMIN"), correctionH.Reject)
		corrections.GET("/my-corrections", middleware.RequireAuth(), correctionH.GetMine)
	}

	videos := api.Group("/videos")
	{
		videos.POST("", middleware.RequireAuth(), middleware.RequireRole("ADMIN"), videoH.Create)
		videos.GET("", videoH.GetAll)
		videos.GET("/:id", videoH.GetByID)
		videos.PUT("/:id", middleware.RequireAuth(), middleware.RequireRole("ADMIN"), videoH.Update)
		videos.DELETE("/:id", middleware.RequireAuth(), middleware.RequireRole("ADMIN"), videoH.Delete)
	}

	videoSeries := api.Group("/video-series")
	{
		videoSeries.POST("", middleware.RequireAuth(), middleware.RequireRole("ADMIN"), videoSeriesH.Create)
		videoSeries.GET("", videoSeriesH.GetAll)
		videoSeries.GET("/:id", videoSeriesH.GetByID)
		videoSeries.PUT("/:id", middleware.RequireAuth(), middleware.RequireRole("ADMIN"), videoSeriesH.Update)
		videoSeries.DELETE("/:id", middleware.RequireAuth(), middleware.RequireRole("ADMIN"), videoSeriesH.Delete)
	}
}
