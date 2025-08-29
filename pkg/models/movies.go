package models

import (
	"fmt"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// Screening is a Screening of a movie at a cinema.
//
// Examples of Screenings are Cinema City Netanya at 2025-04-26 11:00:00, etc.
type Screening struct {
	ID        uint `gorm:"primarykey"`
	MovieID   uint
	ChainName string
	Theater   string
	IsVIP     bool `gorm:"column:is_vip"`
	IsPrime   bool
	Is3D      bool `gorm:"column:is_3d"`
	Time      time.Time
}

// Movie is a movie that is playing at a cinema.
type Movie struct {
	ID         uint   `gorm:"primarykey"`
	Name       string `gorm:"uniqueIndex"`
	ImgURL     string
	Screenings []Screening
}

var db *gorm.DB

// Global is a global instance of the store.
func Db() (*gorm.DB, error) {
	if db != nil {
		return db, nil
	}
	var err error
	db, err = gorm.Open(sqlite.Open("movies.db"), &gorm.Config{
		// Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}
	err = db.AutoMigrate(&Movie{}, &Screening{})
	if err != nil {
		return nil, fmt.Errorf("failed to auto migrate: %w", err)
	}
	return db, nil
}
