package haijiao

import (
  "context"
  "fmt"
  "log"
  "strings"
  "time"

  "github.com/go-redis/redis/v8"
  "github.com/nats-io/nats.go"
  "github.com/urfave/cli/v2"
  "gorm.io/gorm"

  "scraper.local/posts/commands/scrapers/haijiao/users"
  "scraper.local/posts/common"
  models "scraper.local/posts/models/haijiao"
  repositories "scraper.local/posts/repositories/haijiao"
  scrapersRepositories "scraper.local/posts/repositories/scrapers/haijiao"
)

type UsersHandler struct {
  Db                *gorm.DB
  Rdb               *redis.Client
  Ctx               context.Context
  Nats              *nats.Conn
  UsersRepository   *repositories.UsersRepository
  ScraperRepository *scrapersRepositories.UsersRepository
}

func NewUsersCommand() *cli.Command {
  var h UsersHandler
  return &cli.Command{
    Name:  "users",
    Usage: "",
    Before: func(c *cli.Context) error {
      h = UsersHandler{
        Db:   common.NewDB(),
        Rdb:  common.NewRedis(),
        Ctx:  context.Background(),
        Nats: common.NewNats(),
      }
      h.UsersRepository = &repositories.UsersRepository{
        Db:   h.Db,
        Nats: h.Nats,
      }
      return nil
    },
    Subcommands: []*cli.Command{
      users.NewPostsCommand(),
      {
        Name:  "check",
        Usage: "",
        Action: func(c *cli.Context) error {
          if err := h.Check(); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
    },
  }
}

func (h *UsersHandler) Check() (err error) {
  log.Println("users check...")

  uids := h.UsersRepository.Uids(3)

  var user *models.User
  for _, uid := range uids {
    user, err = h.UsersRepository.Get(uid)
    if user.Status != 3 {
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf("locks:posts:scrapers:haijiao:users:check:%v", uid),
    )
    if !mutex.Lock(3 * time.Hour) {
      log.Println("users check has been locked...", uid)
      continue
    }

    err = h.ScraperRepository.Check(uid)
    if err != nil {
      if strings.Contains(err.Error(), "账号已被封禁") {
        h.UsersRepository.Update(user, "status", 4)
      }
      log.Println("users check failed", uid, err.Error())
    } else {
      h.UsersRepository.Update(user, "status", 5)
    }

    mutex.Unlock()
  }
  return
}
