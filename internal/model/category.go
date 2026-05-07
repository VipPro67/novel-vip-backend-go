package model

type Category struct {
	Base
	Name   string  `gorm:"not null" json:"name"`
	Slug   string  `gorm:"not null" json:"slug"`
	Novels []Novel `gorm:"many2many:novel_categories;" json:"-"`
}

type Genre struct {
	Base
	Name   string  `gorm:"not null" json:"name"`
	Slug   string  `gorm:"not null" json:"slug"`
	Novels []Novel `gorm:"many2many:novel_genres;" json:"-"`
}

type Tag struct {
	Base
	Name   string  `gorm:"not null" json:"name"`
	Slug   string  `gorm:"not null" json:"slug"`
	Novels []Novel `gorm:"many2many:novel_tags;" json:"-"`
}
