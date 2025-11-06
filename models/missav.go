package models

import (
  "gorm.io/gorm"
  "scraper.local/posts/models/missav"
)

type Missav struct{}

func NewMissav() *Missav {
  return &Missav{}
}

func (m *Missav) AutoMigrate(db *gorm.DB) (err error) {
  db.AutoMigrate(
    &missav.Post{},
  )
  missav.NewMedia().AutoMigrate(db)
  return
}
