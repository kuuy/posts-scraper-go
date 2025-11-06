package models

import (
  "gorm.io/gorm"
  "scraper.local/posts/models/cloudfront"
)

type Cloudfront struct{}

func NewCloudfront() *Cloudfront {
  return &Cloudfront{}
}

func (m *Cloudfront) AutoMigrate(db *gorm.DB) (err error) {
  db.AutoMigrate(
    &cloudfront.Post{},
    &cloudfront.Tag{},
  )
  cloudfront.NewMedia().AutoMigrate(db)
  return
}
