package config

import (
	"log"

	"gorm.io/gorm"
)

// RunMigrations runs GORM auto-migration for all models.
//
//	func RunMigrations(db *gorm.DB) {
//		log.Println("[database] Running migrations...")
//		err := db.AutoMigrate(
//			// Core auth
//			&model.Role{},
//			&model.User{},
//			&model.RefreshToken{},
//			// Gamification (referenced by User)
//			&model.CultivationRank{},
//			&model.Achievement{},
//			&model.UserAchievement{},
//			&model.UserPreferences{},
//			// Media
//			&model.FileMetadata{},
//			// Novel domain
//			&model.Category{},
//			&model.Genre{},
//			&model.Tag{},
//			&model.VideoSeries{},
//			&model.Video{},
//			&model.Novel{},
//			&model.Chapter{},
//			// Social
//			&model.Comment{},
//			&model.Rating{},
//			&model.Review{},
//			&model.Favorite{},
//			&model.Bookmark{},
//			&model.ReadingHistory{},
//			&model.ReaderSettings{},
//			// Notifications & Chat
//			&model.Notification{},
//			&model.Group{},
//			&model.GroupMember{},
//			&model.Message{},
//			// Moderation
//			&model.Report{},
//			&model.CorrectionRequest{},
//			&model.RoleApprovalRequest{},
//			&model.FeatureRequest{},
//			// Stats & Jobs
//			&model.ViewStat{},
//			&model.NovelSource{},
//			&model.SystemJob{},
//		)
//		if err != nil {
//			log.Fatalf("[database] Migration failed: %v", err)
//		}
//		log.Println("[database] Migrations completed successfully")
//	}
func RunMigrations(db *gorm.DB) {
	log.Println("[database] Skip migrations for existing database")
}
