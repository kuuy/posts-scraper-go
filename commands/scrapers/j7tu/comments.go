package j7tu

import (
  "context"
  "fmt"
  "log"
  "math/rand"
  "strconv"
  "strings"
  "time"

  "github.com/go-redis/redis/v8"
  "github.com/nats-io/nats.go"
  "github.com/urfave/cli/v2"
  "gorm.io/gorm"

  "scraper.local/posts/common"
  "scraper.local/posts/grpc/services"
  "scraper.local/posts/repositories"
  postsRepositories "scraper.local/posts/repositories/j7tu"
  mediaRepositories "scraper.local/posts/repositories/j7tu/media"
  scrapersRepositories "scraper.local/posts/repositories/scrapers/j7tu"
  mediaScrapersRepositories "scraper.local/posts/repositories/scrapers/j7tu/media"
)

type CommentsHandler struct {
  Db                      *gorm.DB
  Rdb                     *redis.Client
  Ctx                     context.Context
  Nats                    *nats.Conn
  CommentsRepository      *postsRepositories.CommentsRepository
  PostsRepository         *postsRepositories.PostsRepository
  UsersRepository         *postsRepositories.UsersRepository
  PhotosRepository        *mediaRepositories.PhotosRepository
  ScraperRepository       *scrapersRepositories.CommentsRepository
  PhotosScraperRepository *mediaScrapersRepositories.PhotosRepository
}

func NewCommentsCommand() *cli.Command {
  var h CommentsHandler
  return &cli.Command{
    Name:  "comments",
    Usage: "",
    Before: func(c *cli.Context) error {
      h = CommentsHandler{
        Db:  common.NewDB(),
        Rdb: common.NewRedis(),
        Ctx: context.Background(),
      }
      h.CommentsRepository = &postsRepositories.CommentsRepository{
        Db: h.Db,
      }
      h.PostsRepository = &postsRepositories.PostsRepository{
        Db: h.Db,
      }
      h.UsersRepository = &postsRepositories.UsersRepository{
        Db: h.Db,
      }
      h.PhotosRepository = &mediaRepositories.PhotosRepository{
        Db: h.Db,
      }
      h.PhotosScraperRepository = &mediaScrapersRepositories.PhotosRepository{
        Db: h.Db,
      }
      h.PhotosScraperRepository.BlobRepository = &repositories.BlobRepository{}
      h.PhotosScraperRepository.BlobRepository.Service = &services.Blob{
        Ctx: h.Ctx,
      }
      h.ScraperRepository = &scrapersRepositories.CommentsRepository{
        Db: h.Db,
      }
      h.ScraperRepository.CommentsRepository = h.CommentsRepository
      h.ScraperRepository.PostsRepository = h.PostsRepository
      h.ScraperRepository.UsersRepository = h.UsersRepository
      h.ScraperRepository.PhotosRepository = h.PhotosRepository
      h.ScraperRepository.PhotosScraperRepository = h.PhotosScraperRepository
      return nil
    },
    Subcommands: []*cli.Command{
      {
        Name:  "listings",
        Usage: "",
        Action: func(c *cli.Context) error {
          if c.Args().Get(0) == "" {
            log.Fatal("source id is empty")
            return nil
          }
          sourceId, err := strconv.ParseInt(c.Args().Get(0), 10, 64)
          if err != nil {
            cli.Exit(err.Error(), 1)
          }
          if err := h.Listings(sourceId); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
    },
  }
}

func (h *CommentsHandler) Listings(sourceId int64) (err error) {
  log.Println(fmt.Sprintf("posts listings [%v] scrapping...", sourceId))
  for i := 1; i <= 150; i++ {
    isEmtpy := false
    for {
      err = h.ScraperRepository.Listings(sourceId, 0, i)
      if err != nil {
        if strings.HasPrefix(err.Error(), "empty list") {
          isEmtpy = true
          break
        }
        log.Println("comments listings scraper failed", sourceId, i, err.Error())
        time.Sleep(time.Duration(5+rand.Intn(10)) * time.Second)
        continue
      }
      log.Println("comments listings scraper", sourceId)
      break
    }
    if isEmtpy {
      h.Rdb.HSet(h.Ctx, "posts:comments:listings:j7tu", sourceId, i)
      break
    }
  }
  return
}
