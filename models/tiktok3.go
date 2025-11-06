package models

import (
  "gorm.io/gorm"
  "scraper.local/posts/models/tiktok3"
)

type Tiktok3 struct{}

func NewTiktok3() *Tiktok3 {
  return &Tiktok3{}
}

func (m *Tiktok3) AutoMigrate(db *gorm.DB) (err error) {
  db.AutoMigrate(
    &tiktok3.Post{},
  )
  tiktok3.NewMedia().AutoMigrate(db)
  return
}
