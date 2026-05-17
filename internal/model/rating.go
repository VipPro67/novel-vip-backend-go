package model

import "github.com/google/uuid"

// Rating maps to `ratings` table
type Rating struct {
	Base

	UserID uuid.UUID `gorm:"type:uuid;not null;index" json:"userId"`
	User   *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`

	NovelID uuid.UUID `gorm:"type:uuid;not null;index" json:"novelId"`
	Novel   *Novel    `gorm:"foreignKey:NovelID" json:"novel,omitempty"`

	Score int `gorm:"not null;check:score >= 1 AND score <= 5" json:"score"`

	Review string `gorm:"type:text" json:"review"`
}

// Review maps to `reviews` table
type Review struct {
	Base

	Title   string `gorm:"not null" json:"title"`
	Content string `gorm:"type:text;not null" json:"content"`
	Rating  int    `gorm:"not null;check:rating >= 1 AND rating <= 5" json:"rating"`

	VerifiedPurchase bool `gorm:"column:is_verified_purchase;default:false" json:"verifiedPurchase"`
	HelpfulVotes     int  `gorm:"default:0" json:"helpfulVotes"`
	UnhelpfulVotes   int  `gorm:"default:0" json:"unhelpfulVotes"`
	IsEdited         bool `gorm:"default:false" json:"isEdited"`

	UserID  uuid.UUID `gorm:"type:uuid;not null;index" json:"userId"`
	User    *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
	NovelID uuid.UUID `gorm:"type:uuid;not null;index" json:"novelId"`
	Novel   *Novel    `gorm:"foreignKey:NovelID" json:"-"`
}
