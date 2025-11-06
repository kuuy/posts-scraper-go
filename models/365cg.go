package models

import (
  "gorm.io/gorm"
  "scraper.local/posts/models/365cg"
)

type Cg365 struct{}

func NewCg365() *Cg365 {
  return &Cg365{}
}

func (m *Cg365) AutoMigrate(db *gorm.DB) (err error) {
  db.AutoMigrate(
    &_365cg.Post{},
    &_365cg.Tag{},
  )
  _365cg.NewMedia().AutoMigrate(db)
  return
}
