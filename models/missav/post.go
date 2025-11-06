package missav

import (
  "gorm.io/datatypes"
  "time"
)

type Post struct {
  ID             string                      `gorm:"size:20;primaryKey"`
  SourceId       int64                       `gorm:"not null"`
  SourceSlug     string                      `gorm:"size:155;not null;uniqueIndex"`
  Uid            int64                       `gorm:"not null"`
  Author         string                      `gorm:"size:50;not null"`
  Topic          string                      `gorm:"size:50;not null"`
  Cover          string                      `gorm:"size:255;not null"`
  Title          string                      `gorm:"size:500;not null"`
  Intro          string                      `gorm:"size:5000;not null"`
  Content        string                      `gorm:"size:50000;not null"`
  Tags           datatypes.JSONSlice[string] `gorm:"size:155;not null"`
  Photos         datatypes.JSONSlice[string] `gorm:"not null"`
  ViewsCount     int64                       `gorm:"not null"`
  RepliesCount   int64                       `gorm:"not null"`
  LikesCount     int64                       `gorm:"not null"`
  FavoritesCount int64                       `gorm:"not null"`
  CommentsCount  int64                       `gorm:"not null"`
  Status         int                         `gorm:"not null;index"`
  CreatedAt      time.Time                   `gorm:"not null"`
  UpdatedAt      time.Time                   `gorm:"not null"`
}

func (m *Post) TableName() string {
  return "missav_posts"
}
