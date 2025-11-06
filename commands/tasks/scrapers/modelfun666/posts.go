package modelfun666

import (
  "context"
  "crypto/sha1"
  "encoding/hex"
  "errors"
  "fmt"
  "log"
  "strconv"
  "strings"
  "time"

  "github.com/go-redis/redis/v8"
  "github.com/nats-io/nats.go"
  "github.com/urfave/cli/v2"
  "gorm.io/datatypes"
  "gorm.io/gorm"

  "scraper.local/posts/common"
  "scraper.local/posts/config"
  postsRepositories "scraper.local/posts/repositories/modelfun666"
  mediaRepositories "scraper.local/posts/repositories/modelfun666/media"
  scrapersRepositories "scraper.local/posts/repositories/scrapers/modelfun666"
  mediaScrapersRepositories "scraper.local/posts/repositories/scrapers/modelfun666/media"
)

type PostsHandler struct {
  Db                      *gorm.DB
  Rdb                     *redis.Client
  Ctx                     context.Context
  Nats                    *nats.Conn
  PostsRepository         *postsRepositories.PostsRepository
  PhotosRepository        *mediaRepositories.PhotosRepository
  ScraperRepository       *scrapersRepositories.PostsRepository
  PhotosScraperRepository *mediaScrapersRepositories.PhotosRepository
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
      h.PostsRepository = &postsRepositories.PostsRepository{
        Db:   h.Db,
        Nats: h.Nats,
      }
      h.PhotosRepository = &mediaRepositories.PhotosRepository{
        Db: h.Db,
      }
      h.ScraperRepository = &scrapersRepositories.PostsRepository{
        Db: h.Db,
      }
      h.ScraperRepository.PostsRepository = h.PostsRepository
      h.ScraperRepository.PhotosRepository = h.PhotosRepository
      h.PhotosScraperRepository = &mediaScrapersRepositories.PhotosRepository{
        Db: h.Db,
      }
      return nil
    },
    Subcommands: []*cli.Command{
      {
        Name:  "detail",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.Detail(limit); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "download",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.Download(limit); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "package",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.Package(limit); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "sync",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.Sync(limit); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
    },
  }
}

func (h *PostsHandler) Detail(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers modelfun666 posts listing [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 0,
  }
  posts := h.PostsRepository.Ranking(
    []string{"source_slug"},
    conditions,
    "",
    1,
    limit,
  )
  for _, post := range posts {
    post, err = h.PostsRepository.Get(post.SourceSlug)
    if err != nil {
      continue
    }
    if post.Status != 0 {
      log.Println("post can not scraper detail now", post.SourceSlug, post.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_TIKTOK3_POSTS_DETAIL, post.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("posts clean [%v] has been locked...", post.SourceSlug))
      continue
    }

    err = h.ScraperRepository.Detail(post.SourceSlug)
    if err != nil {
      log.Println("err", err)
    }
    log.Println("task", post.SourceSlug)

    mutex.Unlock()
  }
  return
}

func (h *PostsHandler) Download(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers modelfun666 posts download [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 2,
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
    if post.Status != 2 {
      log.Println("post can not download now", post.SourceSlug, post.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_TIKTOK3_POSTS_DOWNLOAD, post.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("posts clean [%v] has been locked...", post.ID))
      continue
    }

    isBreak := false
    isNotFound := false
    isScrapped := true

    hash := sha1.Sum([]byte(post.Cover))
    urlSha1 := hex.EncodeToString(hash[:])
    if !h.PhotosRepository.IsExists(post.Cover, urlSha1) {
      err = h.PhotosScraperRepository.Download(post.Cover, urlSha1)
      if err != nil {
        log.Println("photo download err", post.Cover, err)
        isScrapped = false
      }
    }
    log.Println("task", post.ID, post.Cover)

    var photos []string
    for _, url := range post.Photos {
      if url == "" {
        isNotFound = true
        continue
      }
      hash := sha1.Sum([]byte(url))
      urlSha1 := hex.EncodeToString(hash[:])
      if !h.PhotosRepository.IsExists(url, urlSha1) {
        err = h.PhotosScraperRepository.Download(url, urlSha1)
        if err != nil {
          if strings.Contains(err.Error(), "403 Forbidden") {
            isBreak = true
            h.PostsRepository.Update(post, "status", 0)
            break
          } else if strings.HasSuffix(err.Error(), "status[404 Not Found] code[404]") {
            isNotFound = true
          } else if strings.HasSuffix(err.Error(), "unknown format") {
            isBreak = true
            h.PostsRepository.Update(post, "status", 10)
            break
          } else {
            log.Println("photo download err", url, err)
            isScrapped = false
          }
        } else {
          photos = append(photos, url)
        }
      } else {
        photos = append(photos, url)
      }
      log.Println("task", post.SourceSlug, url)
    }

    if isBreak {
      mutex.Unlock()
      continue
    }

    if isNotFound {
      h.PostsRepository.Updates(post, map[string]interface{}{
        "photos": datatypes.NewJSONSlice(photos),
      })
    }

    if isScrapped {
      h.PostsRepository.Updates(post, map[string]interface{}{
        "status": 3,
      })
    }

    log.Println("posts download finished", post.SourceSlug, isScrapped, isNotFound)

    mutex.Unlock()
  }
  return
}

func (h *PostsHandler) Package(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers modelfun666 posts package [%v]...", limit))
  conditions := map[string]interface{}{
    "node":   common.GetEnvInt("SCRAPER_STORAGE_NODE"),
    "status": 3,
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
    if post.Status == 5 {
      log.Println("post has been packaged", post.ID, post.Status)
      continue
    }
    if post.Status != 3 {
      log.Println("post can not package now", post.ID, post.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_TIKTOK3_POSTS_PACKAGE, post.ID),
    )
    if !mutex.Lock(15 * time.Minute) {
      err = errors.New(fmt.Sprintf("posts package [%v] has been locked...", post.ID))
      continue
    }

    err = h.ScraperRepository.Package(post)
    if err != nil {
      log.Println("err", err)
    }
    log.Println("posts package finished", post.SourceSlug)

    mutex.Unlock()
  }
  return
}

func (h *PostsHandler) Sync(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers modelfun666 posts sync [%v]...", limit))
  conditions := map[string]interface{}{
    "node":   common.GetEnvInt("SCRAPER_STORAGE_NODE"),
    "status": 5,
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
    if post.Status == 6 {
      log.Println("post has been synced", post.ID, post.Status)
      continue
    }
    if post.Status != 5 {
      log.Println("post can not sync now", post.ID, post.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_TIKTOK3_POSTS_SYNC, post.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("posts sync [%v] has been locked...", post.ID))
      continue
    }

    err = h.ScraperRepository.Sync(post)
    if err == nil {
      h.PostsRepository.Update(post, "status", 6)
    }

    log.Println("posts sync finished", post.SourceSlug)

    mutex.Unlock()
  }
  return
}
