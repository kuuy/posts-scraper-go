package j7tu

import (
  "gorm.io/datatypes"
  "time"
)

type Post struct {
  ID               string                      `gorm:"size:20;primaryKey"`
  SeriesId         int64                       `gorm:"not null"`
  SourceId         int64                       `gorm:"not null;uniqueIndex"`
  Vol              int64                       `gorm:"not null"`
  Uid              int64                       `gorm:"not null"`
  Author           string                      `gorm:"size:50;not null"`
  Topic            string                      `gorm:"size:50;not null"`
  Cover            string                      `gorm:"size:512;not null"`
  Title            string                      `gorm:"size:300;not null"`
  Content          string                      `gorm:"size:50000;not null"`
  Tags             datatypes.JSONSlice[string] `gorm:"size:155;not null"`
  Audios           datatypes.JSONSlice[string] `gorm:"not null"`
  Photos           datatypes.JSONSlice[string] `gorm:"not null"`
  Videos           datatypes.JSONSlice[string] `gorm:"not null"`
  ViewsCount       int64                       `gorm:"not null"`
  RepliesCount     int64                       `gorm:"not null"`
  LikesCount       int64                       `gorm:"not null"`
  CollectionsCount int64                       `gorm:"not null"`
  CommentsCount    int64                       `gorm:"not null"`
  Status           int                         `gorm:"not null;index"`
  PublishedAt      time.Time                   `gorm:"not null"`
  CreatedAt        time.Time                   `gorm:"not null"`
  UpdatedAt        time.Time                   `gorm:"not null"`
}

func (m *Post) TableName() string {
  return "j7tu_posts"
}
