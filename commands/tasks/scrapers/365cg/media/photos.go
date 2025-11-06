package media

import (
  "context"
  "crypto/sha1"
  "encoding/hex"
  "fmt"
  "gorm.io/datatypes"
  "log"
  "strconv"
  "strings"
  "time"

  "github.com/go-redis/redis/v8"
  "github.com/nats-io/nats.go"
  "github.com/urfave/cli/v2"
  "gorm.io/gorm"

  "scraper.local/posts/common"
  "scraper.local/posts/config"
  postsRepositories "scraper.local/posts/repositories/365cg"
  mediaRepositories "scraper.local/posts/repositories/365cg/media"
  scrapersRepositories "scraper.local/posts/repositories/scrapers/365cg/media"
)

type PhotosHandler struct {
  Db                *gorm.DB
  Rdb               *redis.Client
  Ctx               context.Context
  Nats              *nats.Conn
  PostsRepository   *postsRepositories.PostsRepository
  PhotosRepository  *mediaRepositories.PhotosRepository
  VideosRepository  *mediaRepositories.VideosRepository
  ScraperRepository *scrapersRepositories.PhotosRepository
}

func NewPhotosCommand() *cli.Command {
  var h PhotosHandler
  return &cli.Command{
    Name:  "photos",
    Usage: "",
    Before: func(c *cli.Context) error {
      h = PhotosHandler{
        Db:   common.NewDB(),
        Rdb:  common.NewRedis(),
        Ctx:  context.Background(),
        Nats: common.NewNats(),
      }
      h.PostsRepository = &postsRepositories.PostsRepository{
        Db: h.Db,
      }
      h.PhotosRepository = &mediaRepositories.PhotosRepository{
        Db: h.Db,
      }
      h.VideosRepository = &mediaRepositories.VideosRepository{
        Db: h.Db,
      }
      h.ScraperRepository = &scrapersRepositories.PhotosRepository{
        Db: h.Db,
      }
      return nil
    },
    Action: func(c *cli.Context) error {
      limit, _ := strconv.Atoi(c.Args().Get(0))
      if limit < 20 {
        limit = 20
      }
      if err := h.Process(limit); err != nil {
        return cli.Exit(err.Error(), 1)
      }
      return nil
    },
  }
}

func (h *PhotosHandler) Process(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers 365cg posts media photos scrapping [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 2,
  }
  posts := h.PostsRepository.Ranking(
    []string{
      "id",
      "source_id",
    },
    conditions,
    "source_id",
    2,
    limit,
  )
  for _, post := range posts {
    post, err = h.PostsRepository.Get(post.SourceId)
    if err != nil {
      continue
    }
    if post.Status == 3 {
      log.Println("post's media has been download", post.SourceId, post.Status)
      continue
    }
    if post.Status != 2 {
      log.Println("post's media can not download now", post.SourceId, post.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_TIKTOK3_MEDIA_PHOTOS_PROCESS, post.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      continue
    }

    isNotFound := false
    isScrapped := true

    var photos []string
    if post.Cover != "" {
      photos = append(photos, post.Cover)
    }

    for _, url := range post.Photos {
      hash := sha1.Sum([]byte(url))
      urlSha1 := hex.EncodeToString(hash[:])
      if !h.PhotosRepository.IsExists(url, urlSha1) {
        err = h.ScraperRepository.Download(url, urlSha1)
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
          photos = append(photos, url)
        }
      } else {
        photos = append(photos, url)
      }
      log.Println("task", post.SourceId, url)
    }

    for _, url := range post.Videos {
      hash := sha1.Sum([]byte(url))
      urlSha1 := hex.EncodeToString(hash[:])
      if !h.VideosRepository.IsExists(url, urlSha1) {
        isScrapped = false
        break
      }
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

    mutex.Unlock()
  }

  return
}
