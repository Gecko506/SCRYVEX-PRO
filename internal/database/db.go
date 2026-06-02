package database

import (
	"log"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB(dbPath string) {
	var err error
	DB, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		log.Printf("⚠️ No DB: %v\n", err)
		return
	}
	log.Println("✅ DB Connected")
}

type Camera struct {
	ID             uint           `gorm:"primarykey" json:"id"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
	Name           string         `json:"name"`
	URL            string         `json:"url"`
	Type           string         `json:"type" gorm:"default:generic"`
	Enabled        bool           `json:"enabled" gorm:"default:true"`
	AIStatus       bool           `json:"ai_status" gorm:"default:false"`
	HasAuth        bool           `json:"has_auth" gorm:"default:false"`
	AuthData       string         `json:"auth_data,omitempty"`
	MotionDetected bool           `json:"motion_detected" gorm:"default:false"`
	MotionAt       *time.Time     `json:"motion_at,omitempty"`
}

type Setting struct {
	Key   string `gorm:"primarykey" json:"key"`
	Value string `json:"value"`
}

func Migrate() {
	if DB == nil {
		return
	}
	DB.AutoMigrate(&Camera{}, &Setting{})
	log.Println("✅ Migration Done")
}
