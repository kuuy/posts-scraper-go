package media

import (
  "context"
  "errors"
  "fmt"
  "hash/crc32"
  "log"
  "os"
  "path"
  "strconv"
  "time"

  "github.com/go-redis/redis/v8"
  "github.com/nats-io/nats.go"
  "github.com/urfave/cli/v2"
  "gorm.io/gorm"

  "scraper.local/posts/common"
  "scraper.local/posts/config"
  models "scraper.local/posts/models/cloudfront"
  repositories "scraper.local/posts/repositories/cloudfront"
  mediaRepositories "scraper.local/posts/repositories/cloudfront/media"
)

type VideosHandler struct {
  Db               *gorm.DB
  Rdb              *redis.Client
  Ctx              context.Context
  Nats             *nats.Conn
  PostsRepository  *repositories.PostsRepository
  VideosRepository *mediaRepositories.VideosRepository
}

func NewVideosCommand() *cli.Command {
  var h VideosHandler
  return &cli.Command{
    Name:  "videos",
    Usage: "",
    Before: func(c *cli.Context) error {
      h = VideosHandler{
        Db:  common.NewDB(),
        Rdb: common.NewRedis(),
        Ctx: context.Background(),
      }
      h.PostsRepository = &repositories.PostsRepository{
        Db: h.Db,
      }
      h.VideosRepository = &mediaRepositories.VideosRepository{
        Db: h.Db,
      }
      return nil
    },
    Subcommands: []*cli.Command{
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

func (h *VideosHandler) Sync(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks clouds media videos syncing..."))

  var file *os.File
  var info os.FileInfo
  var post *models.Post
  crc32q := crc32.MakeTable(0xD5828281)
  timestamp := time.Now().Add(-15 * time.Minute).Unix()

  conditions := map[string]interface{}{
    "node":      common.GetEnvInt("SCRAPER_STORAGE_NODE"),
    "is_synced": false,
  }

  videos := h.VideosRepository.Ranking(
    []string{"id", "url", "filehash", "extension"},
    conditions,
    "size",
    1,
    limit,
  )
  for _, video := range videos {
    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_CLOUDS_TIKTOK3_MEDIA_VIDEOS_SYNC, video.Filehash),
    )
    if !mutex.Lock(30 * time.Second) {
      continue
    }

    video, err = h.VideosRepository.Find(video.ID)
    if err != nil {
      continue
    }
    if video.IsSynced {
      log.Println("file sync has been finished", video.ID, video.Url)
      continue
    }

    c := crc32.Checksum([]byte(video.Filehash), crc32q)
    src := fmt.Sprintf(
      "%s/videos/%d/%d/%s.%s",
      common.GetEnvString("SCRAPER_STORAGE_PATH"),
      c/233%50,
      c/89%50,
      video.Filehash,
      video.Extension,
    )

    post, err = h.PostsRepository.GetByVideo(video.Url)
    if err != nil {
      if errors.Is(err, gorm.ErrRecordNotFound) {
        h.VideosRepository.Delete(video)
        os.Remove(src)
      }
      mutex.Unlock()
      continue
    }
    log.Println("post find", post.SourceId)

    dst := path.Join(
      common.GetEnvString("S3FS_STORAGE_PATH"),
      "cloudfront",
      fmt.Sprintf("%v", post.SourceId),
    )

    var dstPath string
    for i, url := range post.Videos {
      if video.Url == url {
        dst = path.Join(dst, "videos")
        dstPath = path.Join(dst, fmt.Sprintf("%d.%s", i+1, video.Extension))
        break
      }
    }
    log.Println("dst", dst)

    if dstPath == "" {
      h.VideosRepository.Delete(video)
      os.Remove(src)
      log.Println("post video not found", post.SourceId, video.Url)
      mutex.Unlock()
      continue
    }

    file, err = os.Open(dstPath)
    if err == nil {
      info, err = file.Stat()
      if err == nil {
        if info.Size() == video.Size {
          log.Println("file sync has been finished", src, dstPath)
          h.VideosRepository.Update(video, "is_synced", true)
          os.Remove(src)
          mutex.Unlock()
          continue
        }
      }
      os.Remove(dstPath)
    }

    _, err = os.Open(fmt.Sprintf(src))
    if err != nil {
      if errors.Is(err, os.ErrNotExist) {
        log.Println("video file not exists", src)
        if video.UpdatedAt.Unix() < timestamp {
          h.VideosRepository.Delete(video)
        }
      }
      mutex.Unlock()
      continue
    }

    err = os.MkdirAll(dst, os.ModePerm)
    if err != nil {
      if common.FileExists(dst) {
        log.Println("file removed", dst)
        os.Remove(dst)
      }
      mutex.Unlock()
      continue
    }

    err = common.Copy(src, dstPath)
    if err == nil {
      log.Println("file sync finished", src, dstPath)
      h.VideosRepository.Update(video, "is_synced", true)
      os.Remove(src)
    }

    mutex.Unlock()
  }
  return
}
