package g4es6wr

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
  "scraper.local/posts/grpc/services"
  "scraper.local/posts/repositories"
  postsRepositories "scraper.local/posts/repositories/g4es6wr"
  mediaRepositories "scraper.local/posts/repositories/g4es6wr/media"
  scrapersRepositories "scraper.local/posts/repositories/scrapers/g4es6wr"
  mediaScrapersRepositories "scraper.local/posts/repositories/scrapers/g4es6wr/media"
)

type PostsHandler struct {
  Db                      *gorm.DB
  Rdb                     *redis.Client
  Ctx                     context.Context
  Nats                    *nats.Conn
  PostsRepository         *postsRepositories.PostsRepository
  PhotosRepository        *mediaRepositories.PhotosRepository
  VideosRepository        *mediaRepositories.VideosRepository
  ScraperRepository       *scrapersRepositories.PostsRepository
  PhotosScraperRepository *mediaScrapersRepositories.PhotosRepository
  VideosScraperRepository *mediaScrapersRepositories.VideosRepository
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
      h.VideosRepository = &mediaRepositories.VideosRepository{
        Db: h.Db,
      }
      h.ScraperRepository = &scrapersRepositories.PostsRepository{
        Db: h.Db,
      }
      h.ScraperRepository.PostsRepository = h.PostsRepository
      h.ScraperRepository.PhotosRepository = h.PhotosRepository
      h.ScraperRepository.VideosRepository = h.VideosRepository
      h.PhotosScraperRepository = &mediaScrapersRepositories.PhotosRepository{
        Db: h.Db,
      }
      h.PhotosScraperRepository.AesRepository = &repositories.AesRepository{}
      h.PhotosScraperRepository.AesRepository.Service = &services.Aes{
        Ctx: h.Ctx,
      }
      h.PhotosScraperRepository.BlobRepository = &repositories.BlobRepository{}
      h.PhotosScraperRepository.BlobRepository.Service = &services.Blob{
        Ctx: h.Ctx,
      }
      h.VideosScraperRepository = &mediaScrapersRepositories.VideosRepository{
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
        Name:  "fix",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.Fix(limit); err != nil {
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
      {
        Name:  "check",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          status := 6
          if c.Args().Get(1) != "" {
            status, _ = strconv.Atoi(c.Args().Get(1))
          }
          if err := h.Check(limit, status); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
    },
  }
}

func (h *PostsHandler) Detail(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers g4es6wr posts listing [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 0,
  }
  posts := h.PostsRepository.Ranking(
    []string{"source_id"},
    conditions,
    "source_id",
    1,
    limit,
  )
  for _, post := range posts {
    post, err = h.PostsRepository.Get(post.SourceId)
    if err != nil {
      continue
    }
    if post.Status != 0 {
      log.Println("post can not scraper detail now", post.SourceId, post.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_TIKTOK3_POSTS_DETAIL, post.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("posts clean [%v] has been locked...", post.SourceId))
      continue
    }

    err = h.ScraperRepository.Detail(post.SourceId)
    if err != nil {
      log.Println("err", err)
    }
    log.Println("task", post.SourceId)

    mutex.Unlock()
  }
  return
}

func (h *PostsHandler) Download(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers g4es6wr posts download [%v]...", limit))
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
      log.Println("post can not download now", post.SourceId, post.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_TIKTOK3_POSTS_DOWNLOAD, post.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("posts clean [%v] has been locked...", post.SourceId))
      continue
    }

    isBreak := false
    isNotFound := false
    isScrapped := true

    if post.Cover != "" {
      hash := sha1.Sum([]byte(post.Cover))
      urlSha1 := hex.EncodeToString(hash[:])
      if !h.PhotosRepository.IsExists(post.Cover, urlSha1) {
        err = h.PhotosScraperRepository.Download(post.Cover, urlSha1)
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
            log.Println("photo download err", post.Cover, err)
            isScrapped = false
          }
        }
      }
    }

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
      log.Println("task", post.SourceId, url)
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

    isNotFound = false

    var videos []string
    for _, url := range post.Videos {
      if url == "" {
        isNotFound = true
        continue
      }
      hash := sha1.Sum([]byte(url))
      urlSha1 := hex.EncodeToString(hash[:])
      if !h.VideosRepository.IsExists(url, urlSha1) {
        err = h.VideosScraperRepository.Download(url, urlSha1)
        if err != nil {
          if strings.Contains(err.Error(), "403 Forbidden") {
            isBreak = true
            h.PostsRepository.Update(post, "status", 0)
            break
          } else if strings.Contains(err.Error(), "404 Not Found") {
            isNotFound = true
          } else if strings.Contains(err.Error(), "Can't detect playlist type") {
            isNotFound = true
          } else {
            log.Println("video download err", url, err)
            isScrapped = false
          }
        } else {
          videos = append(videos, url)
        }
      } else {
        videos = append(videos, url)
      }
      log.Println("task", post.SourceId, url)
    }

    if isBreak {
      mutex.Unlock()
      continue
    }

    if isNotFound {
      h.PostsRepository.Updates(post, map[string]interface{}{
        "videos": datatypes.NewJSONSlice(videos),
      })
    }

    if isScrapped {
      h.PostsRepository.Updates(post, map[string]interface{}{
        "status": 3,
      })
    }

    log.Println("posts download finished", post.SourceId, isScrapped, isNotFound)

    mutex.Unlock()
  }
  return
}

func (h *PostsHandler) Package(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers g4es6wr posts package [%v]...", limit))
  conditions := map[string]interface{}{
    "node":   common.GetEnvInt("SCRAPER_STORAGE_NODE"),
    "status": 3,
  }
  posts := h.PostsRepository.Ranking(
    []string{"id"},
    conditions,
    "source_id",
    1,
    limit,
  )
  for _, post := range posts {
    post, err = h.PostsRepository.Find(post.ID)
    if err != nil {
      continue
    }
    if post.Status == 5 {
      log.Println("post has been packaged", post.SourceId, post.Status)
      continue
    }
    if post.Status != 3 {
      log.Println("post can not package now", post.SourceId, post.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_TIKTOK3_POSTS_PACKAGE, post.ID),
    )
    if !mutex.Lock(15 * time.Minute) {
      err = errors.New(fmt.Sprintf("posts package [%v] has been locked...", post.SourceId))
      continue
    }

    err = h.ScraperRepository.Package(post)
    if err != nil {
      log.Println("err", err)
    }
    log.Println("posts package finished", post.SourceId)

    mutex.Unlock()
  }
  return
}

func (h *PostsHandler) Fix(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers g4es6wr posts fix [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 107,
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
    if post.Status != 107 {
      log.Println("post can not fix now", post.SourceId, post.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_CLOUDFRONT_POSTS_FIX, post.ID),
    )
    if !mutex.Lock(15 * time.Minute) {
      err = errors.New(fmt.Sprintf("posts package [%v] has been locked...", post.SourceId))
      continue
    }

    err = h.ScraperRepository.Fix(post)
    if err != nil {
      log.Println("err", err)
    }
    log.Println("posts package finished", post.SourceId)

    mutex.Unlock()
  }
  return
}

func (h *PostsHandler) Sync(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers g4es6wr posts sync [%v]...", limit))
  conditions := map[string]interface{}{
    "node":   common.GetEnvInt("SCRAPER_STORAGE_NODE"),
    "status": 5,
  }
  posts := h.PostsRepository.Ranking(
    []string{"id"},
    conditions,
    "source_id",
    1,
    limit,
  )
  for _, post := range posts {
    post, err = h.PostsRepository.Find(post.ID)
    if err != nil {
      continue
    }
    if post.Status == 6 {
      log.Println("post has been synced", post.SourceId, post.Status)
      continue
    }
    if post.Status != 5 {
      log.Println("post can not sync now", post.SourceId, post.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_TIKTOK3_POSTS_SYNC, post.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("posts sync [%v] has been locked...", post.SourceId))
      continue
    }

    err = h.ScraperRepository.Sync(post)
    if err == nil {
      h.PostsRepository.Update(post, "status", 6)
    }

    log.Println("posts sync finished", post.SourceId)

    mutex.Unlock()
  }
  return
}

func (h *PostsHandler) Check(limit int, status int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers g4es6wr posts check [%v]...", limit))
  conditions := map[string]interface{}{
    "status": status,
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
    if post.Status != status {
      log.Println("post can not check now", post.SourceId, post.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_CLOUDFRONT_POSTS_CHECK, post.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("posts sync [%v] has been locked...", post.SourceId))
      continue
    }

    err = h.ScraperRepository.Check(post)
    if err != nil {
      log.Println("posts check failed", post.SourceId, err)
    }

    log.Println("posts check finished", post.SourceId)

    mutex.Unlock()
  }
  return
}
