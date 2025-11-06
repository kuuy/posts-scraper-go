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
  models "scraper.local/posts/models/j7tu"
  repositories "scraper.local/posts/repositories/j7tu"
  mediaRepositories "scraper.local/posts/repositories/j7tu/media"
)

type AudiosHandler struct {
  Db               *gorm.DB
  Rdb              *redis.Client
  Ctx              context.Context
  Nats             *nats.Conn
  PostsRepository  *repositories.PostsRepository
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
      h.PostsRepository = &repositories.PostsRepository{
        Db: h.Db,
      }
      h.AudiosRepository = &mediaRepositories.AudiosRepository{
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

func (h *AudiosHandler) Sync(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks clouds media audios syncing..."))

  var file *os.File
  var info os.FileInfo
  var post *models.Post
  crc32q := crc32.MakeTable(0xD5828281)
  timestamp := time.Now().Add(-15 * time.Minute).Unix()

  conditions := map[string]interface{}{
    "node":      common.GetEnvInt("SCRAPER_STORAGE_NODE"),
    "is_synced": false,
  }

  audios := h.AudiosRepository.Ranking(
    []string{"id", "url", "filehash", "extension"},
    conditions,
    "size",
    1,
    limit,
  )
  for _, audio := range audios {
    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_CLOUDS_J7TU_MEDIA_AUDIOS_SYNC, audio.Filehash),
    )
    if !mutex.Lock(50 * time.Minute) {
      continue
    }

    c := crc32.Checksum([]byte(audio.Filehash), crc32q)
    src := fmt.Sprintf(
      "%s/audios/%d/%d/%s.%s",
      common.GetEnvString("SCRAPER_STORAGE_PATH"),
      c/233%50,
      c/89%50,
      audio.Filehash,
      audio.Extension,
    )

    post, err = h.PostsRepository.GetByAudio(audio.Url)
    if err != nil {
      if errors.Is(err, gorm.ErrRecordNotFound) {
        log.Println("posts not exists", audio.Url)
        h.AudiosRepository.Delete(audio)
        os.Remove(src)
      }
      mutex.Unlock()
      continue
    }
    log.Println("posts find", post.SourceId)

    dst := path.Join(
      common.GetEnvString("S3FS_J7TU_STORAGE_PATH"),
      "data",
      fmt.Sprintf("%v", post.Vol),
    )

    if post.Topic == "图文" {
      dst = path.Join(dst, "cover")
    } else if post.Topic == "阅读" {
      dst = path.Join(dst, "fiction")
    } else {
      dst = path.Join(dst, "audio")
    }

    dst = path.Join(dst, "content")

    file, err = os.Open(path.Join(dst, fmt.Sprintf("play.%s", audio.Extension)))
    if err == nil {
      info, err = file.Stat()
      if err == nil {
        if info.Size() == audio.Size {
          log.Println("file sync has been finished", src, dst)
          h.AudiosRepository.Update(audio, "is_synced", true)
          os.Remove(src)
          mutex.Unlock()
          continue
        }
      }
      os.Remove(path.Join(dst, fmt.Sprintf("play.%s", audio.Extension)))
    }

    _, err = os.Open(src)
    if err != nil {
      if errors.Is(err, os.ErrNotExist) {
        log.Println("audio file not exists", src)
        if audio.UpdatedAt.Unix() < timestamp {
          h.AudiosRepository.Delete(audio)
        }
      }
      mutex.Unlock()
      continue
    }

    err = os.MkdirAll(dst, os.ModePerm)
    if err != nil {
      mutex.Unlock()
      continue
    }

    err = common.Copy(src, path.Join(dst, fmt.Sprintf("play.%s", audio.Extension)))
    if err == nil {
      log.Println("file sync finished", src, dst)
      h.AudiosRepository.Update(audio, "is_synced", true)
      os.Remove(src)
    }

    mutex.Unlock()
  }

  return
}
