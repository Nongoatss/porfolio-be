package models

import "time"

// Experience represents a work or internship node on the timeline
type Experience struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	Title       string     `json:"title"`
	Company     string     `json:"company"`
	CompanyLogo string     `json:"companyLogo"`
	Description string     `json:"description"`
	StartDate   time.Time  `json:"startDate"`
	EndDate     *time.Time `json:"endDate"`
	CreatedAt   time.Time  `json:"-"`
}

// GuestbookEntry represents a message left by a visitor
type GuestbookEntry struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `json:"name"` // Can be "Anonymous"
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"createdAt"`
}
