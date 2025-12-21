package entity

import "github.com/google/uuid"

type User struct {
	UserID    uuid.UUID `json:"user_id" gorm:"type:varchar(36);primaryKey"`
	RoleID    uuid.UUID `json:"role_id" gorm:"type:varchar(36);not null"`
	FirstName string    `json:"first_name" gorm:"type:varchar(100);not null"`
	LastName  string    `json:"last_name" gorm:"type:varchar(100);not null"`
	Email     string    `json:"email" gorm:"type:varchar(100);not null;unique"`
	Password  string    `json:"password" gorm:"type:varchar(80);not null"`

	OtpCodes []OtpCode `json:"otp_codes" gorm:"foreignKey:UserID"`
}
