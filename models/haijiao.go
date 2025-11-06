package models

import (
  "gorm.io/gorm"
  "scraper.local/posts/models/haijiao"
)

type Haijiao struct{}

func NewHaijiao() *Haijiao {
  return &Haijiao{}
}

func (m *Haijiao) AutoMigrate(db *gorm.DB) (err error) {
  db.AutoMigrate(
    &haijiao.Channel{},
    &haijiao.User{},
    &haijiao.Post{},
  )
  return
}
