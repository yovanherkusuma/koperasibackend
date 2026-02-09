package models

import "time"

type AdminDeviceToken struct {
	ID           int64
	AdminID      int64
	FCMToken     string
	Platform     string
	LastActiveAt time.Time
}
