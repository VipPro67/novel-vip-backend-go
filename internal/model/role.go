package model

// ERole mirrors the Java ERole enum
type ERole string

const (
	RoleUser   ERole = "USER"
	RoleAuthor ERole = "AUTHOR"
	RoleMod    ERole = "MODERATOR"
	RoleAdmin  ERole = "ADMIN"
	RoleEditor ERole = "EDITOR"
)

// Role maps to the `roles` table
type Role struct {
	ID   int   `gorm:"primaryKey;autoIncrement" json:"id"`
	Name ERole `gorm:"not null" json:"name"`
}
