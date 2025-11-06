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

type CommentsHandler struct {
  Db                      *gorm.DB
  Rdb                     *redis.Client
  Ctx                     context.Context
  Nats                    *nats.Conn
  CommentsRepository      *postsRepositories.CommentsRepository
  PostsRepository         *postsRepositories.PostsRepository
  UsersRepository         *postsRepositories.UsersRepository
  PhotosRepository        *mediaRepositories.PhotosRepository
  ScraperRepository       *scrapersRepositories.CommentsRepository
  PhotosScraperRepository *mediaScrapersRepositories.PhotosRepository
}

func NewCommentsCommand() *cli.Command {
  var h CommentsHandler
  return &cli.Command{
    Name:  "comments",
    Usage: "",
    Before: func(c *cli.Context) error {
      h = CommentsHandler{
        Db:  common.NewDB(),
        Rdb: common.NewRedis(),
        Ctx: context.Background(),
      }
      h.CommentsRepository = &postsRepositories.CommentsRepository{
        Db: h.Db,
      }
      h.PostsRepository = &postsRepositories.PostsRepository{
        Db: h.Db,
      }
      h.UsersRepository = &postsRepositories.UsersRepository{
        Db: h.Db,
      }
      h.PhotosRepository = &mediaRepositories.PhotosRepository{
        Db: h.Db,
      }
      h.PhotosScraperRepository = &mediaScrapersRepositories.PhotosRepository{
        Db: h.Db,
      }
      h.PhotosScraperRepository.BlobRepository = &repositories.BlobRepository{}
      h.PhotosScraperRepository.BlobRepository.Service = &services.Blob{
        Ctx: h.Ctx,
      }
      h.ScraperRepository = &scrapersRepositories.CommentsRepository{
        Db: h.Db,
      }
      h.ScraperRepository.CommentsRepository = h.CommentsRepository
      h.ScraperRepository.PostsRepository = h.PostsRepository
      h.ScraperRepository.UsersRepository = h.UsersRepository
      h.ScraperRepository.PhotosRepository = h.PhotosRepository
      h.ScraperRepository.PhotosScraperRepository = h.PhotosScraperRepository
      return nil
    },
    Subcommands: []*cli.Command{
      {
        Name:  "listings",
        Usage: "",
        Action: func(c *cli.Context) error {
          page, _ := strconv.Atoi(c.Args().Get(0))
          if page < 20 {
            page = 20
          }
          if err := h.Listings(page); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "replies",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.Replies(limit); err != nil {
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
    },
  }
}

func (h *CommentsHandler) Listings(page int) (err error) {
  log.Println(fmt.Sprintf("posts listings [%v] scrapping...", page))
  sourceIds := h.ScraperRepository.SourceIds(106)
  for _, sourceId := range sourceIds {
    count := h.CommentsRepository.Count(map[string]interface{}{
      "source_id": sourceId,
    })
    if count > 0 {
      log.Println("post comments count", sourceId, count)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_J7TU_COMMENTS_LISTINGS, sourceId),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("comment [%v] listings has been locked...", sourceId))
      continue
    }

    for i := 1; i <= 150; i++ {
      isEmtpy := false
      for {
        err = h.ScraperRepository.Listings(sourceId, 0, i)
        if err != nil {
          if strings.HasPrefix(err.Error(), "empty list") {
            isEmtpy = true
            break
          }
          log.Println("comments listings scraper failed", sourceId, i, err.Error())
          time.Sleep(time.Duration(5+rand.Intn(10)) * time.Second)
          continue
        }
        log.Println("comments listings scraper", sourceId)
        break
      }
      if isEmtpy {
        break
      }
    }

    mutex.Unlock()
  }
  return
}

func (h *CommentsHandler) Replies(limit int) (err error) {
  log.Println(fmt.Sprintf("posts replies [%v] scrapping...", limit))
  commentIds := h.ScraperRepository.Ids(1)
  for _, commentId := range commentIds {
    comment, err := h.CommentsRepository.Get(commentId)
    if err != nil {
      continue
    }
    if comment.RepliesCount == 0 {
      h.CommentsRepository.Update(comment, "status", 2)
      continue
    }
    if comment.Status != 1 {
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_J7TU_COMMENTS_REPLIES, comment.SourceId),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("comment [%v] replies has been locked...", comment.SourceId))
      continue
    }

    sourceId := comment.SourceId
    for i := 1; i <= 150; i++ {
      isEmtpy := false
      for {
        err = h.ScraperRepository.Listings(sourceId, comment.CommentId, i)
        if err != nil {
          if strings.HasPrefix(err.Error(), "empty list") {
            isEmtpy = true
            break
          }
          log.Println("comments listings scraper failed", sourceId, i, err.Error())
          time.Sleep(time.Duration(5+rand.Intn(10)) * time.Second)
          continue
        }
        log.Println("comments listings scraper", sourceId, i)
        break
      }
      if isEmtpy {
        h.CommentsRepository.Update(comment, "status", 2)
        break
      }
    }

    mutex.Unlock()
  }
  return
}

func (h *CommentsHandler) Download(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers j7tu comments download [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 2,
  }
  users := h.UsersRepository.Ranking(
    []string{"id"},
    conditions,
    "",
    1,
    limit,
  )
  for _, user := range users {
    user, err = h.UsersRepository.Find(user.ID)
    if err != nil {
      continue
    }
    if user.Status != 2 {
      log.Println("post can not download now", user.Uid, user.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_J7TU_COMMENTS_DOWNLOAD, user.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("posts clean [%v] has been locked...", user.Uid))
      continue
    }

    if user.Avatar != "" {
      hash := sha1.Sum([]byte(user.Avatar))
      urlSha1 := hex.EncodeToString(hash[:])
      if !h.PhotosRepository.IsExists(user.Avatar, urlSha1) {
        err = h.PhotosScraperRepository.Download(user.Avatar, urlSha1)
        if err != nil {
          if strings.Contains(err.Error(), "403 Forbidden") {
            h.UsersRepository.Update(user, "status", 4)
            break
          } else if strings.HasSuffix(err.Error(), "status[404 Not Found] code[404]") {
            h.UsersRepository.Update(user, "status", 4)
            break
          } else if strings.HasSuffix(err.Error(), "unknown format") {
            h.UsersRepository.Update(user, "status", 10)
            break
          } else {
            log.Println("photo download err", user.Avatar, err)
          }
        } else {
          h.UsersRepository.Update(user, "status", 3)
        }
      } else {
        h.UsersRepository.Update(user, "status", 3)
      }
    }

    log.Println("comments user avatar download finished", user.Uid)

    mutex.Unlock()
  }

  photos := h.CommentsRepository.RankingPhotos(
    []string{"id"},
    conditions,
    "",
    1,
    limit,
  )
  for _, photo := range photos {
    photo, err = h.CommentsRepository.FindPhoto(photo.ID)
    if err != nil {
      continue
    }
    if photo.Status != 2 {
      log.Println("comments photo can not download now", photo.SourceId, photo.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_J7TU_COMMENTS_DOWNLOAD, photo.UrlSha1),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("comment download [%v] has been locked...", photo.UrlSha1))
      continue
    }

    hash := sha1.Sum([]byte(photo.Url))
    urlSha1 := hex.EncodeToString(hash[:])
    if !h.PhotosRepository.IsExists(photo.Url, urlSha1) {
      err = h.PhotosScraperRepository.Download(photo.Url, urlSha1)
      if err != nil {
        if strings.Contains(err.Error(), "403 Forbidden") {
          h.CommentsRepository.UpdatePhoto(photo, "status", 4)
          continue
        } else if strings.HasSuffix(err.Error(), "status[404 Not Found] code[404]") {
          h.CommentsRepository.UpdatePhoto(photo, "status", 4)
          continue
        } else if strings.HasSuffix(err.Error(), "unknown format") {
          h.CommentsRepository.UpdatePhoto(photo, "status", 10)
          continue
        } else {
          log.Println("photo download err", photo.Url, err)
        }
      } else {
        h.CommentsRepository.UpdatePhoto(photo, "status", 3)
      }
    } else {
      h.CommentsRepository.UpdatePhoto(photo, "status", 3)
    }

    log.Println("comments photo download finished", photo.SourceId, photo.ReplyId, photo.PhotoId)

    mutex.Unlock()
  }

  return
}

func (h *CommentsHandler) Package(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers j7tu comments package [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 106,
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
    if post.Status != 106 {
      log.Println("post comments can not package now", post.SourceId, post.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_J7TU_COMMENTS_PACKAGE, post.SourceId),
    )
    if !mutex.Lock(15 * time.Minute) {
      err = errors.New(fmt.Sprintf("posts package [%v] has been locked...", post.SourceId))
      continue
    }

    isExists, _ := h.Rdb.SIsMember(h.Ctx, "posts:comments:package:j7tu", post.SourceId).Result()
    if isExists {
      continue
    }

    err = h.ScraperRepository.Package(post)
    if err != nil {
      log.Println("err", err)
    }
    log.Println("posts package finished", post.SourceId)

    h.Rdb.SAdd(h.Ctx, "posts:comments:package:j7tu", post.SourceId)

    mutex.Unlock()
  }

  return
}

func (h *CommentsHandler) Check(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers j7tu comments check [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 5,
  }
  users := h.UsersRepository.Ranking(
    []string{"id"},
    conditions,
    "",
    1,
    limit,
  )
  for _, user := range users {
    user, err = h.UsersRepository.Find(user.ID)
    if err != nil {
      continue
    }
    if user.Status != 5 {
      log.Println("comments user can not check now", user.Uid, user.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_J7TU_COMMENTS_CHECK, user.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("comments user check [%v] has been locked...", user.Uid))
      continue
    }

    err = h.ScraperRepository.Check(user)
    if err == nil {
      log.Println("comments user check failed", user.Uid, err)
    }

    log.Println("comments user check finished", user.Uid)

    mutex.Unlock()
  }
  return
}

func (h *CommentsHandler) Fix(page int) (err error) {
  log.Println(fmt.Sprintf("posts fix [%v] scrapping...", page))
  sourceIds := h.ScraperRepository.SourceIds(9)
  for _, sourceId := range sourceIds {

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_J7TU_COMMENTS_LISTINGS, sourceId),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("comment [%v] listings has been locked...", sourceId))
      continue
    }

    for i := 1; i <= 150; i++ {
      isEmtpy := false
      for {
        err = h.ScraperRepository.Listings(sourceId, 0, i)
        if err != nil {
          if strings.HasPrefix(err.Error(), "empty list") {
            isEmtpy = true
            break
          }
          log.Println("comments listings scraper failed", sourceId, i, err.Error())
          time.Sleep(time.Duration(5+rand.Intn(10)) * time.Second)
          continue
        }
        log.Println("comments listings scraper", sourceId)
        break
      }
      if isEmtpy {
        break
      }
    }

    mutex.Unlock()
  }
  return
}
