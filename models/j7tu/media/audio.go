package media

import (
  "time"
)

type Audio struct {
  ID        string    `gorm:"size:20;primaryKey"`
  Url       string    `gorm:"size:1024;not null;"`
  UrlSha1   string    `gorm:"size:40;not null;index"`
  Mime      string    `gorm:"size:30;not null"`
  Size      int64     `gorm:"not null"`
  Node      int       `gorm:"not null;index:idx_j7tu_media_audios_sync,priority:1"`
  CloudUrl  string    `gorm:"size:155;not null"`
  Filehash  string    `gorm:"size:64;not null;index"`
  Extension string    `gorm:"size:10;not null"`
  IsSynced  bool      `gorm:"not null;index:idx_j7tu_media_audios_sync,priority:2"`
  Timestamp int64     `gorm:"not null;index:idx_j7tu_media_audios,priority:1"`
  Status    int       `gorm:"not null;index:idx_j7tu_media_audios,priority:2"`
  CreatedAt time.Time `gorm:"not null"`
  UpdatedAt time.Time `gorm:"not null"`
}

func (m *Audio) TableName() string {
  return "j7tu_media_audios"
}
