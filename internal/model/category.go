package model

type Category struct {
	Base
	Name        string  `gorm:"not null" json:"name"`
	Slug        string  `gorm:"not null" json:"slug"`
	Description string  `gorm:"type:text" json:"description"`
	Novels      []Novel `gorm:"many2many:novel_categories;" json:"-"`
}

type Genre struct {
	Base
	Name        string  `gorm:"not null" json:"name"`
	Slug        string  `gorm:"not null" json:"slug"`
	Description string  `gorm:"type:text" json:"description"`
	Novels      []Novel `gorm:"many2many:novel_genres;" json:"-"`
}

type Tag struct {
	Base
	Name        string  `gorm:"not null" json:"name"`
	Slug        string  `gorm:"not null" json:"slug"`
	Description string  `gorm:"type:text" json:"description"`
	Novels      []Novel `gorm:"many2many:novel_tags;" json:"-"`
}
