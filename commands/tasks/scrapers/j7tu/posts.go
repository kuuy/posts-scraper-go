package j7tu

import (
  "context"
  "crypto/sha1"
  "encoding/hex"
  "encoding/json"
  "errors"
  "fmt"
  "hash/crc32"
  "io"
  "log"
  "os"
  "path"
  "slices"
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
  PhotosRepository        *mediaRepositories.PhotosRepository
  AudiosRepository        *mediaRepositories.AudiosRepository
  VideosRepository        *mediaRepositories.VideosRepository
  ScraperRepository       *scrapersRepositories.PostsRepository
  PhotosScraperRepository *mediaScrapersRepositories.PhotosRepository
  AudiosScraperRepository *mediaScrapersRepositories.AudiosRepository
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
      h.ScraperRepository.AudiosRepository = h.AudiosRepository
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
        Name:  "re-package",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.RePackage(limit); err != nil {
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
          if err := h.Check(limit); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "clean",
        Usage: "",
        Action: func(c *cli.Context) error {
          if err := h.Clean(); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
    },
  }
}

func (h *PostsHandler) Detail(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers j7tu posts listing [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 0,
  }
  posts := h.PostsRepository.Ranking(
    []string{"source_id"},
    conditions,
    "",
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
  log.Println(fmt.Sprintf("tasks scrapers j7tu posts download [%v]...", limit))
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

    var audios []string
    for _, url := range post.Audios {
      if url == "" {
        isNotFound = true
        continue
      }
      hash := sha1.Sum([]byte(url))
      urlSha1 := hex.EncodeToString(hash[:])
      if !h.AudiosRepository.IsExists(url, urlSha1) {
        err = h.AudiosScraperRepository.Download(url, urlSha1)
        if err != nil {
          if strings.Contains(err.Error(), "403 Forbidden") {
            isBreak = true
            h.PostsRepository.Update(post, "status", 0)
            break
          } else if strings.Contains(err.Error(), "404 Not Found") {
            isNotFound = true
          } else {
            log.Println("video download err", url, err)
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

    if isBreak {
      mutex.Unlock()
      continue
    }

    if isNotFound {
      h.PostsRepository.Updates(post, map[string]interface{}{
        "audios": datatypes.NewJSONSlice(audios),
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
  log.Println(fmt.Sprintf("tasks scrapers j7tu posts package [%v]...", limit))
  conditions := map[string]interface{}{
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

func (h *PostsHandler) RePackage(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers j7tu posts re package [%v]...", limit))
  conditions := map[string]interface{}{
    "status": []int{9, 106},
  }
  posts := h.PostsRepository.Ranking(
    []string{"id"},
    conditions,
    "source_id",
    1,
    limit,
  )

  //for _, post := range posts {
  //  post, err = h.PostsRepository.Find(post.ID)
  //  if err != nil {
  //    continue
  //  }
  //  if post.Status != 9 && post.Status != 106 {
  //    log.Println("post can not re package now", post.SourceId, post.Status)
  //    continue
  //  }
  //  if post.Uid == 0 {
  //    err = h.ScraperRepository.Vol(post.SourceId)
  //    if err != nil {
  //      log.Println("error", err, post.SourceId)
  //    }
  //  }
  //}

  for _, post := range posts {
    post, err = h.PostsRepository.Find(post.ID)
    if err != nil {
      continue
    }
    if post.Status != 9 && post.Status != 106 {
      log.Println("post can not re package now", post.SourceId, post.Status)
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

    err = h.ScraperRepository.RePackage(post)
    if err != nil {
      log.Println("err", err)
    }
    log.Println("posts package finished", post.SourceId)

    mutex.Unlock()
  }
  return
}

func (h *PostsHandler) Fix(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers j7tu posts fix [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 22,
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
    if post.Status != 22 {
      log.Println("post can not fix now", post.SourceId, post.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_CLOUDFRONT_POSTS_FIX, post.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("posts fix [%v] has been locked...", post.SourceId))
      continue
    }

    crc32q := crc32.MakeTable(0xD5828281)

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

    var dstPath string

    if post.Cover != "" {
      hash := sha1.Sum([]byte(post.Cover))
      urlSha1 := hex.EncodeToString(hash[:])
      if h.PhotosRepository.IsExists(post.Cover, urlSha1) {
        for {
          photo, err := h.PhotosRepository.Get(post.Cover, urlSha1)
          if err != nil {
            log.Println("cover not exists", err)
            break
          }

          dstPath = path.Join(dst, "content", fmt.Sprintf("cover.%s", photo.Extension))
          log.Println("dstPath", dstPath)

          c := crc32.Checksum([]byte(photo.Filehash), crc32q)
          src := fmt.Sprintf(
            "%s/photos/%d/%d/%s.%s",
            common.GetEnvString("SCRAPER_STORAGE_PATH"),
            c/233%50,
            c/89%50,
            photo.Filehash,
            photo.Extension,
          )

          file, err := os.Open(dstPath)
          if err == nil {
            info, err := file.Stat()
            if err == nil {
              if info.Size() == photo.Size {
                log.Println("file sync has been finished", src, dstPath)
                if photo.IsSynced == false {
                  h.PhotosRepository.Update(photo, "is_synced", true)
                }
                break
              }
            }
            os.Remove(dstPath)
          }

          _, err = os.Open(fmt.Sprintf(src))
          if err != nil {
            if errors.Is(err, os.ErrNotExist) {
              log.Println("cover file not exists", src)
              h.PhotosRepository.Delete(photo)
              err = h.PhotosScraperRepository.Download(post.Cover, urlSha1)
              if err != nil {
                log.Println("cover download error", post.Cover, err)
                continue
              }
              log.Println("cover download finished", post.Cover)
            }
            _, err = os.Open(fmt.Sprintf(src))
            if err != nil {
              log.Println("cover open failed", err)
              continue
            }
            log.Println("photo file download again", src)
          }

          err = os.MkdirAll(dst, os.ModePerm)
          if err != nil {
            if common.FileExists(dst) {
              log.Println("file removed", dst)
              os.Remove(dst)
            }
            continue
          }

          err = common.Copy(src, dstPath)
          if err == nil {
            log.Println("file sync finished", src, dstPath)
            h.PhotosRepository.Update(photo, "is_synced", true)
          }
          break
        }
      }
    }

    for i, url := range post.Photos {
      hash := sha1.Sum([]byte(url))
      urlSha1 := hex.EncodeToString(hash[:])
      if h.PhotosRepository.IsExists(url, urlSha1) {
        photo, err := h.PhotosRepository.Get(url, urlSha1)
        if err != nil {
          log.Println("photo not exists", i, err)
          break
        }
        dstPath = path.Join(dst, "content", fmt.Sprintf("pic_%d.%s", i, photo.Extension))
        log.Println("fix photos dstPath", dstPath)

        c := crc32.Checksum([]byte(photo.Filehash), crc32q)
        src := fmt.Sprintf(
          "%s/photos/%d/%d/%s.%s",
          common.GetEnvString("SCRAPER_STORAGE_PATH"),
          c/233%50,
          c/89%50,
          photo.Filehash,
          photo.Extension,
        )

        file, err := os.Open(dstPath)
        if err == nil {
          info, err := file.Stat()
          if err == nil {
            if info.Size() == photo.Size {
              log.Println("file sync has been finished", src, dstPath)
              if photo.IsSynced == false {
                h.PhotosRepository.Update(photo, "is_synced", true)
              }
              continue
            }
          }
          os.Remove(dstPath)
        }

        _, err = os.Open(fmt.Sprintf(src))
        if err != nil {
          if errors.Is(err, os.ErrNotExist) {
            log.Println("photo file not exists", src)
            h.PhotosRepository.Delete(photo)
            err = h.PhotosScraperRepository.Download(url, urlSha1)
            if err != nil {
              log.Println("photo file download failed", err)
              continue
            }
          }
          _, err = os.Open(fmt.Sprintf(src))
          if err != nil {
            log.Println("photo file open failed", err)
            continue
          }
          log.Println("photo file download finished", src)
        }

        err = os.MkdirAll(dst, os.ModePerm)
        if err != nil {
          if common.FileExists(dst) {
            log.Println("file removed", dst)
            os.Remove(dst)
          }
          continue
        }

        err = common.Copy(src, dstPath)
        if err == nil {
          log.Println("photo file sync finished", src, dstPath)
          h.PhotosRepository.Update(photo, "is_synced", true)
        }
      } else {
        log.Println("photo file not exists", i, url)
      }
      log.Println("task", post.SourceId, url)
    }

    for i, url := range post.Audios {
      hash := sha1.Sum([]byte(url))
      urlSha1 := hex.EncodeToString(hash[:])
      if h.AudiosRepository.IsExists(url, urlSha1) {
        audio, err := h.AudiosRepository.Get(url, urlSha1)
        if err != nil {
          log.Println("audio not exists", post.SourceId, i, err)
          break
        }
        dstPath = path.Join(dst, "content", fmt.Sprintf("play.%s", audio.Extension))
        log.Println("fix photos dstPath", dstPath)

        c := crc32.Checksum([]byte(audio.Filehash), crc32q)
        src := fmt.Sprintf(
          "%s/audios/%d/%d/%s.%s",
          common.GetEnvString("SCRAPER_STORAGE_PATH"),
          c/233%50,
          c/89%50,
          audio.Filehash,
          audio.Extension,
        )

        file, err := os.Open(dstPath)
        if err == nil {
          info, err := file.Stat()
          if err == nil {
            if info.Size() == audio.Size {
              log.Println("file sync has been finished", src, dstPath)
              if audio.IsSynced == false {
                h.AudiosRepository.Update(audio, "is_synced", true)
              }
              continue
            }
          }
          os.Remove(dstPath)
        }

        _, err = os.Open(fmt.Sprintf(src))
        if err != nil {
          if errors.Is(err, os.ErrNotExist) {
            log.Println("photo file not exists", src)
            h.AudiosRepository.Delete(audio)
            err = h.AudiosScraperRepository.Download(url, urlSha1)
            if err != nil {
              log.Println("photo file download failed", err)
              continue
            }
          }
          _, err = os.Open(fmt.Sprintf(src))
          if err != nil {
            log.Println("photo file open failed", err)
            continue
          }
          log.Println("photo file download finished", src)
        }

        err = os.MkdirAll(dst, os.ModePerm)
        if err != nil {
          if common.FileExists(dst) {
            log.Println("file removed", dst)
            os.Remove(dst)
          }
          continue
        }

        err = common.Copy(src, dstPath)
        if err == nil {
          log.Println("photo file sync finished", src, dstPath)
          h.AudiosRepository.Update(audio, "is_synced", true)
        }
      } else {
        log.Println("audio file not exists", i, url)
      }
      log.Println("task", post.SourceId, url)
    }

    log.Println("posts fix finished", post.SourceId)

    h.PostsRepository.Updates(post, map[string]interface{}{
      "status": 2,
    })

    mutex.Unlock()
  }
  return
}

func (h *PostsHandler) Sync(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers j7tu posts sync [%v]...", limit))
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

func (h *PostsHandler) Check(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers j7tu posts check [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 6,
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
    if post.Status != 6 {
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
    if err == nil {
      log.Println("posts check failed", post.SourceId, err)
    }

    log.Println("posts check finished", post.SourceId)

    mutex.Unlock()
  }
  return
}

func (h *PostsHandler) Clean() (err error) {
  log.Println("tasks scrapers j7tu posts clean ...")

  conditions := map[string]interface{}{
    "status": 106,
  }
  posts := h.PostsRepository.Ranking(
    []string{"vol"},
    conditions,
    "",
    1,
    100000,
  )
  var vols []int64
  for _, post := range posts {
    vols = append(vols, post.Vol)
  }

  dst := path.Join(
    common.GetEnvString("S3FS_J7TU_STORAGE_PATH"),
    "data",
  )

  entries, err := os.ReadDir(dst)
  if err != nil {
    return
  }

  for _, entry := range entries {
    var vol int64
    vol, err = strconv.ParseInt(entry.Name(), 10, 64)
    if err != nil {
      log.Println("entry not valid", entry.Name())
      continue
    }
    if !slices.Contains(vols, vol) {
      if _, err = os.Stat(path.Join(dst, entry.Name(), "cover")); err == nil {
        os.RemoveAll(path.Join(dst, entry.Name(), "cover"))
      }
      if _, err = os.Stat(path.Join(dst, entry.Name(), "audio")); err == nil {
        os.RemoveAll(path.Join(dst, entry.Name(), "cover"))
      }
      continue
    }

    for _, item := range []string{"cover", "audio"} {
      log.Println("remove", entry.Name(), item)

      var file *os.File
      file, err = os.Open(path.Join(dst, entry.Name(), item, "detail.json"))
      if err != nil {
        log.Println("detail.json open error", err)
        continue
      }
      buf, _ := io.ReadAll(file)
      var data map[string]interface{}
      json.Unmarshal(buf, &data)

      var photos []string
      if data["seriesCover"] != nil {
        for _, photo := range data["seriesCover"].([]interface{}) {
          photos = append(photos, photo.(string))
        }
      }

      var subEntries []os.DirEntry
      subEntries, err = os.ReadDir(path.Join(dst, entry.Name(), item, "content"))
      if err == nil {
        for _, subEntry := range subEntries {
          if strings.HasPrefix(subEntry.Name(), "cover") {
            if subEntry.Name() != data["cover"].(string) {
              log.Println("cover remove", path.Join(dst, entry.Name(), item, "content", subEntry.Name()))
              os.Remove(path.Join(dst, entry.Name(), item, "content", subEntry.Name()))
            }
          }
          if strings.HasPrefix(subEntry.Name(), "pic_") {
            if !slices.Contains(photos, subEntry.Name()) {
              log.Println("photo remove", path.Join(dst, entry.Name(), item, "content", subEntry.Name()))
              os.Remove(path.Join(dst, entry.Name(), item, "content", subEntry.Name()))
            }
          }
          if strings.HasPrefix(subEntry.Name(), "play") {
            if subEntry.Name() != data["audioUrl"].(string) {
              log.Println("audio remove", path.Join(dst, entry.Name(), item, "content", subEntry.Name()))
              os.Remove(path.Join(dst, entry.Name(), item, "content", subEntry.Name()))
            }
          }
        }
      }
    }
  }

  return
}
