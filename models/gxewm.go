package models

import (
  "gorm.io/gorm"
  "scraper.local/posts/models/gxewm"
)

type Gxewm struct{}

func NewGxewm() *Gxewm {
  return &Gxewm{}
}

func (m *Gxewm) AutoMigrate(db *gorm.DB) (err error) {
  db.AutoMigrate(
    &gxewm.Post{},
    &gxewm.Tag{},
  )
  gxewm.NewMedia().AutoMigrate(db)
  return
}
