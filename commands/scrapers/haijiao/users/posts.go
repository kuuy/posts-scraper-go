package users

import (
  "context"
  "errors"
  "fmt"
  "github.com/go-redis/redis/v8"
  "github.com/nats-io/nats.go"
  "github.com/urfave/cli/v2"
  "gorm.io/gorm"
  "log"
  "math/rand"
  models "scraper.local/posts/models/haijiao"
  "strings"
  "time"

  "scraper.local/posts/common"
  repositories "scraper.local/posts/repositories/haijiao"
  scrapersRepositories "scraper.local/posts/repositories/scrapers/haijiao/users"
)

type PostsHandler struct {
  Db                *gorm.DB
  Rdb               *redis.Client
  Ctx               context.Context
  Nats              *nats.Conn
  PostsRepository   *repositories.PostsRepository
  UsersRepository   *repositories.UsersRepository
  ScraperRepository *scrapersRepositories.PostsRepository
}

func NewPostsCommand() *cli.Command {
  var h PostsHandler
  return &cli.Command{
    Name:  "posts",
    Usage: "",
    Before: func(c *cli.Context) error {
      h = PostsHandler{
        Db:   common.NewDB(),
        Rdb:  common.NewRedis(),
        Ctx:  context.Background(),
        Nats: common.NewNats(),
      }
      h.PostsRepository = &repositories.PostsRepository{
        Db:   h.Db,
        Nats: h.Nats,
      }
      h.UsersRepository = &repositories.UsersRepository{
        Db:   h.Db,
        Nats: h.Nats,
      }
      h.ScraperRepository = &scrapersRepositories.PostsRepository{
        Db: h.Db,
      }
      h.ScraperRepository.PostsRepository = h.PostsRepository
      return nil
    },
    Subcommands: []*cli.Command{
      {
        Name:  "listings",
        Usage: "",
        Action: func(c *cli.Context) (err error) {
          if err = h.Listings(); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return
        },
      },
    },
  }
}

func (h *PostsHandler) Listings() (err error) {
  log.Println(fmt.Sprintf("users posts listings scrapping..."))

  uids := h.PostsRepository.Uids()

  var user *models.User
  for _, uid := range uids {
    user, err = h.UsersRepository.Get(uid)
    if errors.Is(err, gorm.ErrRecordNotFound) {
      h.UsersRepository.Create(uid, 1, 1)
      user, err = h.UsersRepository.Get(uid)
      if errors.Is(err, gorm.ErrRecordNotFound) {
        continue
      }
    } else {
      if user.Status != 1 {
        continue
      }
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf("locks:posts:scrapers:haijiao:posts:listings:%v", uid),
    )
    if !mutex.Lock(3 * time.Hour) {
      log.Println("posts listings has been locked...", uid)
      continue
    }

    log.Println("uid", uid)

    for {
      err = h.ScraperRepository.Listings(user.Uid, user.Page)
      if err != nil {
        if strings.HasPrefix(err.Error(), "empty list") {
          h.UsersRepository.Update(user, "status", 3)
          break
        }
        log.Println("posts listings scraper failed", user.Page, err.Error())
        time.Sleep(time.Duration(5+rand.Intn(10)) * time.Second)
        break
      }
      h.UsersRepository.Update(user, "page", user.Page)
      log.Println("posts listings scraper", user.Uid, user.Page)
      user.Page += 1
    }

    mutex.Unlock()
  }
  return
}
