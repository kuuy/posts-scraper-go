package media

import (
  "context"
  "crypto/sha1"
  "encoding/hex"
  "fmt"
  "log"

  "github.com/go-redis/redis/v8"
  "github.com/urfave/cli/v2"
  "gorm.io/gorm"

  "scraper.local/posts/common"
  mediaRepositories "scraper.local/posts/repositories/j7tu/media"
  scrapersRepositories "scraper.local/posts/repositories/scrapers/j7tu/media"
)

type AudiosHandler struct {
  Db               *gorm.DB
  Rdb              *redis.Client
  Ctx              context.Context
  Repository       *scrapersRepositories.AudiosRepository
  AudiosRepository *mediaRepositories.AudiosRepository
}

func NewAudiosCommand() *cli.Command {
  var h AudiosHandler
  return &cli.Command{
    Name:  "audios",
    Usage: "",
    Before: func(c *cli.Context) error {
      h = AudiosHandler{
        Db:  common.NewDB(),
        Rdb: common.NewRedis(),
        Ctx: context.Background(),
      }
      h.Repository = &scrapersRepositories.AudiosRepository{
        Db: h.Db,
      }
      h.AudiosRepository = &mediaRepositories.AudiosRepository{
        Db: h.Db,
      }
      return nil
    },
    Action: func(c *cli.Context) error {
      url := c.Args().Get(0)
      if url == "" {
        log.Fatal("audio url can not be empty")
        return nil
      }
      if err := h.Download(url); err != nil {
        return cli.Exit(err.Error(), 1)
      }
      return nil
    },
  }
}

func (h *AudiosHandler) Download(url string) (err error) {
  log.Println(fmt.Sprintf("audio %v scrapping...", url))
  hash := sha1.Sum([]byte(url))
  urlSha1 := hex.EncodeToString(hash[:])
  if h.AudiosRepository.IsExists(url, urlSha1) {
    log.Println(fmt.Sprintf("audio %v exists", url))
    return
  }
  return h.Repository.Download(url, urlSha1)
}
