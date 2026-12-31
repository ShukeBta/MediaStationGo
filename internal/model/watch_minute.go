package model

// WatchMinute stores the union of observed wall-clock seconds per account.
// Bit 0 is the first second in this UTC minute. No media or device IDs are stored.
type WatchMinute struct {
	UserID  string `gorm:"primaryKey;size:36"`
	Minute  int64  `gorm:"primaryKey;autoIncrement:false"`
	Seconds int64  `gorm:"not null"`
}

const WatchTrackingSince = "device.watch_tracking_since"
