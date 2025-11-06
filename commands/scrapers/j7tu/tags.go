package j7tu

import (
  "github.com/urfave/cli/v2"
  "gorm.io/gorm"
  "log"

  "scraper.local/posts/common"
  repositories "scraper.local/posts/repositories/j7tu"
  scrapersRepositories "scraper.local/posts/repositories/scrapers/j7tu"
)

type TagsHandler struct {
  Db                *gorm.DB
  ScraperRepository *scrapersRepositories.TagsRepository
}

func NewTagsCommand() *cli.Command {
  var h TagsHandler
  return &cli.Command{
    Name:  "tags",
    Usage: "",
    Before: func(c *cli.Context) error {
      h = TagsHandler{
        Db: common.NewDB(),
      }
      h.ScraperRepository = &scrapersRepositories.TagsRepository{
        Db: h.Db,
      }
      h.ScraperRepository.TagsRepository = &repositories.TagsRepository{
        Db: h.Db,
      }
      return nil
    },
    Subcommands: []*cli.Command{
      {
        Name:  "listings",
        Usage: "",
        Action: func(c *cli.Context) error {
          if err := h.Listings(); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
    },
  }
}

func (h *TagsHandler) Listings() (err error) {
  log.Println("tags listings...")
  return h.ScraperRepository.Listings()
}
