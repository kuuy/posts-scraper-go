package haijiao

import "time"

type Channel struct {
  ID        string    `gorm:"size:20;primaryKey"`
  SourceId  int64     `gorm:"not null;uniqueIndex"`
  ParentId  int64     `gorm:"not null"`
  Title     string    `gorm:"size:300;not null"`
  Page      int       `gorm:"not null"`
  Status    int       `gorm:"not null;index"`
  CreatedAt time.Time `gorm:"not null"`
  UpdatedAt time.Time `gorm:"not null"`
}

func (m *Channel) TableName() string {
  return "haijiao_channels"
}
