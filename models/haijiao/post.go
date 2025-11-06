package haijiao

import (
  "time"
)

type Post struct {
  ID        string    `gorm:"size:20;primaryKey"`
  ChannelId int64     `gorm:"not null;"`
  SourceId  int64     `gorm:"not null;uniqueIndex"`
  Uid       int64     `gorm:"not null"`
  Author    string    `gorm:"size:50;not null"`
  Title     string    `gorm:"size:300;not null"`
  Status    int       `gorm:"not null;index"`
  CreatedAt time.Time `gorm:"not null"`
  UpdatedAt time.Time `gorm:"not null"`
}

func (m *Post) TableName() string {
  return "haijiao_posts"
}
