package models

import (
  "gorm.io/gorm"
  "scraper.local/posts/models/modelfun666"
)

type Modelfun666 struct{}

func NewModelfun666() *Modelfun666 {
  return &Modelfun666{}
}

func (m *Modelfun666) AutoMigrate(db *gorm.DB) (err error) {
  db.AutoMigrate(
    &modelfun666.Post{},
  )
  modelfun666.NewMedia().AutoMigrate(db)
  return
}
