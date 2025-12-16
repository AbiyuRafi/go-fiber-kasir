package models

type UserRole string

const (
	RoleAdmin UserRole = "admin"
	RoleStaff UserRole = "staff"
)

type User struct {
	ID       uint     `json:"id" gorm:"primaryKey"`
	Name     string   `json:"name"`
	Email    *string  `json:"email" gorm:"unique"`
	Password string   `json:"password"`
	Role     UserRole `json:"role" gorm:"type:varchar(10)"`
}
