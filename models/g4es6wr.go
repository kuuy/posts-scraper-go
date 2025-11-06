package models

import (
  "gorm.io/gorm"
  "scraper.local/posts/models/g4es6wr"
)

type G4es6wr struct{}

func NewG4es6wr() *G4es6wr {
  return &G4es6wr{}
}

func (m *G4es6wr) AutoMigrate(db *gorm.DB) (err error) {
  db.AutoMigrate(
    &g4es6wr.Post{},
    &g4es6wr.Tag{},
  )
  g4es6wr.NewMedia().AutoMigrate(db)
  return
}
