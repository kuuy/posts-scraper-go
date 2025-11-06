package haijiao

import "time"

type User struct {
  ID        string    `gorm:"size:20;primaryKey"`
  Uid       int64     `gorm:"not null;uniqueIndex"`
  Page      int       `gorm:"not null"`
  Status    int       `gorm:"not null;index"`
  CreatedAt time.Time `gorm:"not null"`
  UpdatedAt time.Time `gorm:"not null"`
}

func (m *User) TableName() string {
  return "haijiao_users"
}
