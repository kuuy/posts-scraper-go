package j7tu

import (
  "context"
  "crypto/sha1"
  "encoding/hex"
  "errors"
  "fmt"
  "log"
  "math/rand"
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
  postsRepositories "scraper.local/posts/repositories/j7tu"
  mediaRepositories "scraper.local/posts/repositories/j7tu/media"
  scrapersRepositories "scraper.local/posts/repositories/scrapers/j7tu"
  mediaScrapersRepositories "scraper.local/posts/repositories/scrapers/j7tu/media"
)

type PostsHandler struct {
  Db                      *gorm.DB
  Rdb                     *redis.Client
  Ctx                     context.Context
  Nats                    *nats.Conn
  PostsRepository         *postsRepositories.PostsRepository
  TagsRepository          *postsRepositories.TagsRepository
  PhotosRepository        *mediaRepositories.PhotosRepository
  AudiosRepository        *mediaRepositories.AudiosRepository
  VideosRepository        *mediaRepositories.VideosRepository
  ScraperRepository       *scrapersRepositories.PostsRepository
  PhotosScraperRepository *mediaScrapersRepositories.PhotosRepository
  AudiosScraperRepository *mediaScrapersRepositories.AudiosRepository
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
      h.TagsRepository = &postsRepositories.TagsRepository{
        Db: h.Db,
      }
      h.PhotosRepository = &mediaRepositories.PhotosRepository{
        Db: h.Db,
      }
      h.AudiosRepository = &mediaRepositories.AudiosRepository{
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
      h.PhotosScraperRepository.BlobRepository = &repositories.BlobRepository{}
      h.PhotosScraperRepository.BlobRepository.Service = &services.Blob{
        Ctx: h.Ctx,
      }
      h.AudiosScraperRepository = &mediaScrapersRepositories.AudiosRepository{
        Db: h.Db,
      }
      return nil
    },
    Subcommands: []*cli.Command{
      {
        Name:  "day",
        Usage: "",
        Action: func(c *cli.Context) (err error) {
          keyword := c.Args().Get(0)
          if err := h.Day(keyword); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "listings",
        Usage: "",
        Action: func(c *cli.Context) (err error) {
          kind := 3
          if c.Args().Get(0) != "" {
            kind, _ = strconv.Atoi(c.Args().Get(0))
          }
          if c.Args().Get(1) == "" {
            log.Fatal("keyword is empty")
            return nil
          }
          keyword := c.Args().Get(1)
          current := 1
          last := 130
          if c.Args().Get(2) != "" {
            current, _ = strconv.Atoi(c.Args().Get(2))
          }
          if c.Args().Get(3) != "" {
            last, _ = strconv.Atoi(c.Args().Get(3))
          }
          if current < 1 {
            log.Fatal("current is less than 1")
            return nil
          }
          if current > last {
            log.Fatal("current is big than last")
            return nil
          }
          if err := h.Listings(kind, keyword, current, last); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "detail",
        Usage: "",
        Action: func(c *cli.Context) error {
          if c.Args().Get(0) == "" {
            log.Fatal("source id is empty")
            return nil
          }
          sourceID, err := strconv.ParseInt(c.Args().Get(0), 10, 64)
          if err != nil {
            cli.Exit(err.Error(), 1)
          }
          if err = h.Detail(sourceID); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "download",
        Usage: "",
        Action: func(c *cli.Context) error {
          if c.Args().Get(0) == "" {
            log.Fatal("source id is empty")
            return nil
          }
          sourceID, err := strconv.ParseInt(c.Args().Get(0), 10, 64)
          if err != nil {
            cli.Exit(err.Error(), 1)
          }
          if err = h.Download(sourceID); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "package",
        Usage: "",
        Action: func(c *cli.Context) error {
          if c.Args().Get(0) == "" {
            log.Fatal("source id is empty")
            return nil
          }
          sourceID, err := strconv.ParseInt(c.Args().Get(0), 10, 64)
          if err != nil {
            cli.Exit(err.Error(), 1)
          }
          if err = h.Package(sourceID); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "clean",
        Usage: "",
        Action: func(c *cli.Context) error {
          if c.Args().Get(0) == "" {
            log.Fatal("source id is empty")
            return nil
          }
          sourceID, err := strconv.ParseInt(c.Args().Get(0), 10, 64)
          if err != nil {
            cli.Exit(err.Error(), 1)
          }
          if err = h.Clean(sourceID); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "sync",
        Usage: "",
        Action: func(c *cli.Context) error {
          if c.Args().Get(0) == "" {
            log.Fatal("source id is empty")
            return nil
          }
          sourceID, err := strconv.ParseInt(c.Args().Get(0), 10, 64)
          if err != nil {
            cli.Exit(err.Error(), 1)
          }
          if err = h.Sync(sourceID); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
    },
  }
}

func (h *PostsHandler) Day(keyword string) (err error) {
  log.Println(fmt.Sprintf("posts day [%v] scrapping...", keyword))
  var publishedAt time.Time
  if keyword == "0000-00-00" {
    publishedAt, _ = time.Parse("2006-01-02", time.Now().Format("2006-01-02"))
  } else {
    publishedAt, _ = time.Parse("2006-01-02", keyword)
  }
  for {
    isEmpty := false
    for {
      err = h.ScraperRepository.Day(publishedAt.Format("2006-01-02"))
      if err != nil {
        if strings.HasPrefix(err.Error(), "empty list") {
          isEmpty = true
          log.Println("published at", publishedAt.Format("2006-01-02"))
          break
        }
        log.Println("posts listings scraper failed", err.Error())
        time.Sleep(time.Duration(5+rand.Intn(10)) * time.Second)
        continue
      }
      log.Println("posts day scraper", publishedAt.Format("2006-01-02"))
      break
    }
    if isEmpty {
      break
    }
    if publishedAt.Year() < 2022 {
      break
    }
    if keyword != "0000-00-00" {
      break
    }
    publishedAt = publishedAt.AddDate(0, 0, -1)
  }
  err = h.ScraperRepository.Day(publishedAt.Format("2006-01-02"))
  log.Println("posts day scraper", keyword)
  return
}

func (h *PostsHandler) Listings(kind int, keyword string, current, last int) (err error) {
  log.Println(fmt.Sprintf("posts listings [%v][%s][%v][%v] scrapping...", kind, keyword, current, last))
  var publishedAt time.Time
  if keyword == "0000-00" {
    publishedAt, _ = time.Parse("2006-01", time.Now().Format("2006-01"))
  } else {
    publishedAt, _ = time.Parse("2006-01", keyword)
  }
  for {
    for i := current; i <= last; i++ {
      h.Rdb.HSet(h.Ctx, "posts:listings:j7tu", keyword, i)
      isEmpty := false
      for {
        err = h.ScraperRepository.Listings(kind, publishedAt.Format("2006-01"), i)
        if err != nil {
          if strings.HasPrefix(err.Error(), "empty list") {
            isEmpty = true
            publishedAt = publishedAt.AddDate(0, -1, 0)
            current = 1
            log.Println("published at", publishedAt.Format("200601"))
            break
          }
          log.Println("posts listings scraper failed", i, err.Error())
          time.Sleep(time.Duration(5+rand.Intn(10)) * time.Second)
          continue
        }
        log.Println("posts listings scraper", keyword, i)
        break
      }
      if isEmpty {
        break
      }
    }
    if keyword == "0000-00" {
      break
    }
    if publishedAt.Year() < 2022 {
      break
    }
  }
  return
}

func (h *PostsHandler) Detail(sourceID int64) (err error) {
  log.Println(fmt.Sprintf("posts detail [%v] scrapping...", sourceID))
  err = h.ScraperRepository.Detail(sourceID)
  log.Println("posts detail scraper")
  return
}

func (h *PostsHandler) Download(sourceID int64) (err error) {
  log.Println(fmt.Sprintf("posts download [%v] scrapping...", sourceID))
  post, err := h.PostsRepository.Get(sourceID)
  if err != nil {
    return
  }
  if post.Status != 2 {
    log.Println("post can not download now", post.SourceId, post.Status)
    return
  }

  mutex := common.NewMutex(
    h.Rdb,
    h.Ctx,
    fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_TIKTOK3_MEDIA_PHOTOS_PROCESS, post.ID),
  )
  if !mutex.Lock(3 * time.Hour) {
    err = errors.New(fmt.Sprintf("posts download [%v] has been locked...", sourceID))
    return
  }
  defer mutex.Unlock()

  isNotFound := false
  isScrapped := true

  if post.Cover != "" {
    hash := sha1.Sum([]byte(post.Cover))
    urlSha1 := hex.EncodeToString(hash[:])
    if !h.PhotosRepository.IsExists(post.Cover, urlSha1) {
      err = h.PhotosScraperRepository.Download(post.Cover, urlSha1)
      if err != nil {
        log.Println("err", err)
        isScrapped = false
      }
    }
  }

  var photos []string
  for _, url := range post.Photos {
    hash := sha1.Sum([]byte(url))
    urlSha1 := hex.EncodeToString(hash[:])
    if !h.PhotosRepository.IsExists(url, urlSha1) {
      err = h.PhotosScraperRepository.Download(url, urlSha1)
      if err != nil {
        if strings.HasSuffix(err.Error(), "status[404 Not Found] code[404]") {
          isNotFound = true
        } else if strings.HasSuffix(err.Error(), "code = Code(500) desc = decrypt failure") {
          isNotFound = true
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

  if isNotFound {
    h.PostsRepository.Updates(post, map[string]interface{}{
      "photos": datatypes.NewJSONSlice(photos),
    })
    isNotFound = false
  }

  var audios []string
  for _, url := range post.Audios {
    hash := sha1.Sum([]byte(url))
    urlSha1 := hex.EncodeToString(hash[:])
    if !h.AudiosRepository.IsExists(url, urlSha1) {
      err = h.AudiosScraperRepository.Download(url, urlSha1)
      if err != nil {
        if strings.HasSuffix(err.Error(), "status[404 Not Found] code[404]") {
          isNotFound = true
        } else if strings.HasSuffix(err.Error(), "code = Code(500) desc = decrypt failure") {
          isNotFound = true
        } else {
          log.Println("err", err)
          isScrapped = false
        }
      } else {
        audios = append(audios, url)
      }
    } else {
      audios = append(audios, url)
    }
    log.Println("task", post.SourceId, url)
  }

  if isNotFound {
    h.PostsRepository.Updates(post, map[string]interface{}{
      "audios": datatypes.NewJSONSlice(audios),
    })
  }

  if isScrapped {
    h.PostsRepository.Updates(post, map[string]interface{}{
      "status": 3,
    })
  }

  log.Println("posts download finished", post.SourceId, isScrapped, isNotFound)
  return
}

func (h *PostsHandler) Package(sourceID int64) (err error) {
  log.Println(fmt.Sprintf("posts package [%v] scrapping...", sourceID))

  post, err := h.PostsRepository.Get(sourceID)
  if err != nil {
    return
  }
  if post.Status == 5 {
    log.Println("post has been packaged", post.SourceId, post.Status)
    return
  }
  if post.Status != 3 {
    log.Println("post can not package now", post.SourceId, post.Status)
    return
  }

  mutex := common.NewMutex(
    h.Rdb,
    h.Ctx,
    fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_TIKTOK3_POSTS_PACKAGE, post.ID),
  )
  if !mutex.Lock(15 * time.Minute) {
    err = errors.New(fmt.Sprintf("posts download [%v] has been locked...", sourceID))
    return
  }
  defer mutex.Unlock()

  err = h.ScraperRepository.Package(post)

  log.Println("posts package finished", post.SourceId)
  return
}

func (h *PostsHandler) Clean(sourceID int64) (err error) {
  log.Println(fmt.Sprintf("posts package [%v] scrapping...", sourceID))

  post, err := h.PostsRepository.Get(sourceID)
  if err != nil {
    return
  }

  mutex := common.NewMutex(
    h.Rdb,
    h.Ctx,
    fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_TIKTOK3_POSTS_CLEAN, post.ID),
  )
  if !mutex.Lock(15 * time.Minute) {
    err = errors.New(fmt.Sprintf("posts clean [%v] has been locked...", sourceID))
    return
  }
  defer mutex.Unlock()

  err = h.ScraperRepository.Clean(post)

  log.Println("posts clean finished", post.SourceId)
  return
}

func (h *PostsHandler) Sync(sourceID int64) (err error) {
  log.Println(fmt.Sprintf("posts sync [%v] scrapping...", sourceID))

  post, err := h.PostsRepository.Get(sourceID)
  if err != nil {
    return
  }
  if post.Status == 6 {
    log.Println("post has been synced", post.SourceId, post.Status)
    return
  }
  if post.Status != 5 {
    log.Println("post can not sync now", post.SourceId, post.Status)
    return
  }

  mutex := common.NewMutex(
    h.Rdb,
    h.Ctx,
    fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_TIKTOK3_POSTS_SYNC, post.ID),
  )
  if !mutex.Lock(15 * time.Minute) {
    err = errors.New(fmt.Sprintf("posts clean [%v] has been locked...", sourceID))
    return
  }
  defer mutex.Unlock()

  err = h.ScraperRepository.Sync(post)
  if err == nil {
    err = h.ScraperRepository.Clean(post)
    if err == nil {
      h.PostsRepository.Updates(post, map[string]interface{}{
        "status": 6,
      })
    }
  }

  log.Println("posts sync finished", post.SourceId)
  return
}
