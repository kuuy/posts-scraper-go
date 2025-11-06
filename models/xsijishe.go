package models

import (
  "gorm.io/gorm"
  "scraper.local/posts/models/xsijishe"
)

type Xsijishe struct{}

func NewXsijishe() *Xsijishe {
  return &Xsijishe{}
}

func (m *Xsijishe) AutoMigrate(db *gorm.DB) (err error) {
  db.AutoMigrate(
    &xsijishe.Post{},
  )
  xsijishe.NewMedia().AutoMigrate(db)
  return
}
