package commands

import (
  "log"

  "github.com/urfave/cli/v2"
  "gorm.io/gorm"

  "scraper.local/posts/common"
  "scraper.local/posts/models"
)

type DbHandler struct {
  Db *gorm.DB
}

func NewDbCommand() *cli.Command {
  var h DbHandler
  return &cli.Command{
    Name:  "db",
    Usage: "",
    Before: func(c *cli.Context) error {
      h = DbHandler{
        Db: common.NewDB(),
      }
      return nil
    },
    Subcommands: []*cli.Command{
      {
        Name:  "migrate",
        Usage: "",
        Action: func(c *cli.Context) error {
          if err := h.migrate(); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
    },
  }
}

func (h *DbHandler) migrate() error {
  log.Println("process migrator")
  h.Db.AutoMigrate(
    &models.Admin{},
  )
  models.NewTiktok3().AutoMigrate(h.Db)
  models.NewModelfun666().AutoMigrate(h.Db)
  models.NewCloudfront().AutoMigrate(h.Db)
  models.NewG4es6wr().AutoMigrate(h.Db)
  models.NewCg365().AutoMigrate(h.Db)
  models.NewChigua().AutoMigrate(h.Db)
  models.NewGxewm().AutoMigrate(h.Db)
  models.NewJ7tu().AutoMigrate(h.Db)
  models.NewMissav().AutoMigrate(h.Db)
  models.NewXsijishe().AutoMigrate(h.Db)
  models.NewHaijiao().AutoMigrate(h.Db)
  return nil
}
