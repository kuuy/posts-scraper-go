package models

import (
  "gorm.io/gorm"
  "scraper.local/posts/models/chigua"
)

type Chigua struct{}

func NewChigua() *Chigua {
  return &Chigua{}
}

func (m *Chigua) AutoMigrate(db *gorm.DB) (err error) {
  db.AutoMigrate(
    &chigua.Post{},
    &chigua.Tag{},
  )
  chigua.NewMedia().AutoMigrate(db)
  return
}
