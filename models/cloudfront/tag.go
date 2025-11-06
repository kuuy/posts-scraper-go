package cloudfront

import (
  "time"
)

type Tag struct {
  ID        string    `gorm:"size:20;primaryKey"`
  Category  string    `gorm:"size:155;not null"`
  Title     string    `gorm:"size:155;not null;uniqueIndex"`
  CreatedAt time.Time `gorm:"not null"`
  UpdatedAt time.Time `gorm:"not null"`
}

func (m *Tag) TableName() string {
  return "cloudfront_tags"
}
