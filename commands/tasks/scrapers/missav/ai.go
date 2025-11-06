package missav

import (
  "context"
  "errors"
  "fmt"
  "log"
  "strconv"
  "time"

  "github.com/go-redis/redis/v8"
  "github.com/nats-io/nats.go"
  "github.com/urfave/cli/v2"
  "gorm.io/gorm"

  "scraper.local/posts/common"
  "scraper.local/posts/config"
  "scraper.local/posts/grpc/services"
  postsRepositories "scraper.local/posts/repositories/missav"
  scrapersRepositories "scraper.local/posts/repositories/scrapers/missav"
)

type AiHandler struct {
  Db              *gorm.DB
  Rdb             *redis.Client
  Ctx             context.Context
  Nats            *nats.Conn
  PostsRepository *postsRepositories.PostsRepository
  AiRepository    *scrapersRepositories.AiRepository
}

func NewAiCommand() *cli.Command {
  var h AiHandler
  return &cli.Command{
    Name:  "ai",
    Usage: "",
    Before: func(c *cli.Context) error {
      h = AiHandler{
        Db:   common.NewDB(),
        Rdb:  common.NewRedis(),
        Ctx:  context.Background(),
        Nats: common.NewNats(),
      }
      h.PostsRepository = &postsRepositories.PostsRepository{
        Db: h.Db,
      }
      h.AiRepository = &scrapersRepositories.AiRepository{
        Db: h.Db,
      }
      h.AiRepository.Service = &services.Ai{
        Ctx: h.Ctx,
      }
      h.AiRepository.PostsRepository = h.PostsRepository
      return nil
    },
    Subcommands: []*cli.Command{
      {
        Name:  "translate",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.Translate(limit); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
    },
  }
}

func (h *AiHandler) Translate(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers missav posts ai translate [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 1,
  }
  posts := h.PostsRepository.Ranking(
    []string{"id"},
    conditions,
    "",
    1,
    limit,
  )
  for _, post := range posts {
    post, err = h.PostsRepository.Find(post.ID)
    if err != nil {
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_MISSAV_AI_TRANSLATE, post.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("posts ai translate [%v] has been locked...", post.SourceSlug))
      continue
    }

    err = h.AiRepository.Translate(post)
    if err != nil {
      log.Println("err", err)
    }
    log.Println("task", post.SourceSlug)

    mutex.Unlock()
  }
  return
}
