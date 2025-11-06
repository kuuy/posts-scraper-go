package j7tu

import (
  "bytes"
  "crypto/md5"
  "crypto/sha1"
  "encoding/base64"
  "encoding/hex"
  "encoding/json"
  "errors"
  "fmt"
  "hash/crc32"
  "io"
  "log"
  "net"
  "net/http"
  "os"
  "path"
  "strings"
  "time"

  "gorm.io/gorm"

  "scraper.local/posts/common"
  models "scraper.local/posts/models/j7tu"
  mediaModels "scraper.local/posts/models/j7tu/media"
  repositories "scraper.local/posts/repositories/j7tu"
  mediaRepositories "scraper.local/posts/repositories/j7tu/media"
  mediaScrapersRepositories "scraper.local/posts/repositories/scrapers/j7tu/media"
)

type CommentsRepository struct {
  Db                      *gorm.DB
  PhotosRepository        *mediaRepositories.PhotosRepository
  PostsRepository         *repositories.PostsRepository
  UsersRepository         *repositories.UsersRepository
  CommentsRepository      *repositories.CommentsRepository
  PhotosScraperRepository *mediaScrapersRepositories.PhotosRepository
}

func (r *CommentsRepository) Ids(status int) []int64 {
  var ids []int64
  r.Db.Model(&models.Comment{}).Select("comment_id").Where("reply_id=0 and status=?", status).Find(&ids)
  return ids
}

func (r *CommentsRepository) SourceIds(status int) []int64 {
  var ids []int64
  r.Db.Model(&models.Post{}).Select("source_id").Where("status", status).Find(&ids)
  return ids
}

func (r *CommentsRepository) Listings(sourceId int64, commentId int64, current int) (err error) {
  tr := &http.Transport{
    DisableKeepAlives: true,
  }

  proxy := common.GetEnvString("J7TU_PROXY")
  if proxy != "" {
    tr.DialContext = (&common.ProxySession{
      Proxy: fmt.Sprintf("%v?timeout=30s", proxy),
    }).DialContext
  } else {
    tr.DialContext = (&net.Dialer{}).DialContext
  }

  httpClient := &http.Client{
    Transport: tr,
    Timeout:   time.Duration(50) * time.Second,
  }

  timestamp := time.Now().Unix()

  headers := map[string]string{
    "Content-Type":       "application/x-www-form-urlencoded;charset=utf-8",
    "User-Agent":         "Dalvik/2.1.0 (Linux; U; Android 11; RMX3241 Build/RP1A.200720.011)",
    "sec-ch-ua":          "Not_A Brand\";v=\"8\", \"Chromium\";v=\"120\", \"Google Chrome\";v=\"120\"",
    "sec-ch-ua-mobile":   "?1",
    "sec-ch-ua-platform": "Android",
    "sec-fetch-mode":     "cors",
    "sec-fetch-dest":     "empty",
    "sec-fetch-site":     "cross-site",
    "Ip":                 "0.0.0.0",
    "Token":              common.GetEnvString("J7TU_TOKEN"),
    "Uuid":               common.GetEnvString("J7TU_UUID"),
    "User-Key":           common.GetEnvString("J7TU_OAUTH_ID"),
    "Platform":           "3",
    "Sign":               "",
    "App-Version":        common.GetEnvString("J7TU_VERSION"),
    "Timestamp":          fmt.Sprint(timestamp),
  }

  location := fmt.Sprintf("%v/v2.5/comment/list", common.GetEnvString("J7TU_API_URL"))
  if commentId > 0 {
    location = fmt.Sprintf("%v/v2.5/comment/detail", common.GetEnvString("J7TU_API_URL"))
  }

  payload := fmt.Sprintf(
    "article_id=%v&page=%v&size=20&sorting=likes",
    sourceId,
    current,
  )
  if commentId > 0 {
    payload = fmt.Sprintf(
      "comment_id=%v&page=%v&size=20&sorting=likes",
      commentId,
      current,
    )
  }

  key := common.GetEnvString("J7TU_AES_KEY")
  iv := common.GetEnvString("J7TU_AES_IV")

  cipherText, err := common.EncryptAES128([]byte(payload), []byte(key), []byte(iv))
  cipherBase64 := base64.StdEncoding.EncodeToString(cipherText)

  content := fmt.Sprintf(
    "0.0.0.0.3.%v.%v.%v",
    timestamp,
    common.GetEnvString("J7TU_OAUTH_ID"),
    common.GetEnvString("J7TU_UUID"),
  )
  sign := fmt.Sprintf("%x", md5.Sum([]byte(content)))
  content = fmt.Sprintf("%v%v", sign, common.GetEnvString("J7TU_SIGN_KEY"))
  headers["Sign"] = fmt.Sprintf("%x", md5.Sum([]byte(content)))

  req, _ := http.NewRequest("POST", location, bytes.NewBufferString(cipherBase64))
  for key, val := range headers {
    req.Header.Set(key, val)
  }
  resp, err := httpClient.Do(req)
  if err != nil {
    return
  }
  defer resp.Body.Close()

  if resp.StatusCode != http.StatusOK {
    err = errors.New(
      fmt.Sprintf(
        "request error: status[%s] code[%d]",
        resp.Status,
        resp.StatusCode,
      ),
    )
    return
  }

  body, _ := io.ReadAll(resp.Body)

  if !strings.Contains(string(body), `"Code"`) {
    cipherText, _ = base64.StdEncoding.DecodeString(string(body))
    body, err = common.DecryptAES128(cipherText, []byte(key), []byte(iv))
    if err != nil {
      return
    }
  }

  var result *ApiResponse
  json.Unmarshal(body, &result)
  if result.Code != 200 {
    err = errors.New(
      fmt.Sprintf(
        "api error: code[%d] %v",
        result.Code,
        result.Message,
      ),
    )
    return
  }

  var listings *CommentListingsResponse
  json.Unmarshal(body, &listings)

  if len(listings.Data) == 0 {
    err = errors.New(
      fmt.Sprintf(
        "empty list: [%v]",
        current,
      ),
    )
    return
  }

  for _, item := range listings.Data {
    if strings.HasPrefix(item.Avatar, "/") {
      item.Avatar = fmt.Sprintf("https://jmtp.whtrny.com%v", item.Avatar)
    }

    var user *models.User
    if item.Uid > 0 {
      user, err = r.UsersRepository.Get(item.Uid)
      if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
          var lastUid int64
          lastUid, err = r.UsersRepository.LastUid()
          if lastUid < 100000000 {
            item.Uid = 100000000
          } else {
            item.Uid = lastUid + 1
          }
          r.UsersRepository.Create(
            item.Uid,
            item.Author,
            item.Avatar,
            item.Sex,
            2,
          )
        }
      } else {
        if item.Sex != user.Sex {
          r.UsersRepository.Update(user, "sex", item.Sex)
        }
      }
    } else {
      user, err = r.UsersRepository.GetByNickname(item.Author)
      if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
          var lastUid int64
          lastUid, err = r.UsersRepository.LastUid()
          if lastUid < 100000000 {
            item.Uid = 100000000
          } else {
            item.Uid = lastUid + 1
          }
          r.UsersRepository.Create(
            item.Uid,
            item.Author,
            item.Avatar,
            item.Sex,
            2,
          )
        }
      } else {
        if item.Sex != user.Sex {
          r.UsersRepository.Update(user, "sex", item.Sex)
        }
        item.Uid = user.Uid
      }
    }

    for i, image := range item.Images {
      if !strings.HasPrefix(image.Url, "http") {
        image.Url = fmt.Sprintf("https://jmtp.whtrny.com%v", image.Url)
      }
      r.CommentsRepository.SavePhoto(item.ID, item.ReplyID, i, image.Url)
    }

    publishedAt, _ := time.Parse("2006-01-02 15:04:05", item.PublishedAt)
    if !r.CommentsRepository.IsExists(item.ID) {
      r.CommentsRepository.Create(
        sourceId,
        item.ID,
        item.ReplyID,
        item.Uid,
        item.Author,
        item.Content,
        item.RepliesCount,
        item.LikesCount,
        item.DislikesCount,
        publishedAt,
        1,
      )
    }

    log.Println("item", item)
  }

  return
}

func (r *CommentsRepository) PackageUser(user *models.User) (err error) {
  var file *os.File
  var info os.FileInfo
  crc32q := crc32.MakeTable(0xD5828281)
  timestamp := time.Now().Add(-15 * time.Minute).Unix()

  if user.Avatar != "" {
    hash := sha1.Sum([]byte(user.Avatar))
    urlSha1 := hex.EncodeToString(hash[:])
    var photo *mediaModels.Photo
    photo, err = r.PhotosRepository.Get(user.Avatar, urlSha1)
    if err != nil {
      if errors.Is(err, gorm.ErrRecordNotFound) {
        r.UsersRepository.Update(user, "status", 2)
      }
      log.Println("package posts cover error", user.Avatar)
      return
    }

    c := crc32.Checksum([]byte(photo.Filehash), crc32q)
    src := fmt.Sprintf(
      "%s/photos/%d/%d/%s.%s",
      common.GetEnvString("SCRAPER_STORAGE_PATH"),
      c/233%50,
      c/89%50,
      photo.Filehash,
      photo.Extension,
    )

    dst := path.Join(
      common.GetEnvString("SCRAPER_STORAGE_PATH"),
      "j7tu",
      "users",
    )

    dstPath := path.Join(dst, fmt.Sprintf("pic_%v.%s", user.Uid, photo.Extension))

    file, err = os.Open(dstPath)
    if err == nil {
      info, err = file.Stat()
      if err == nil {
        if info.Size() == photo.Size {
          log.Println("file sync has been finished", src, dstPath)
          if user.Status == 3 {
            r.PhotosRepository.Update(photo, "is_synced", true)
            r.UsersRepository.Update(user, "status", 5)
          }
          return
        }
      }
      os.Remove(dstPath)
    }

    _, err = os.Open(fmt.Sprintf(src))
    if err != nil {
      if errors.Is(err, os.ErrNotExist) {
        log.Println("photo file not exists", src)
        if photo.UpdatedAt.Unix() < timestamp {
          r.PhotosRepository.Delete(photo)
          r.UsersRepository.Update(user, "status", 2)
        }
      }
      return
    }

    err = os.MkdirAll(dst, os.ModePerm)
    if err != nil {
      if common.FileExists(dst) {
        log.Println("file removed", dst)
        os.Remove(dst)
      }
      return
    }

    err = common.Copy(src, dstPath)
    if err == nil {
      log.Println("file sync finished", src, dstPath)
      if user.Status == 3 {
        r.PhotosRepository.Update(photo, "is_synced", true)
        r.UsersRepository.Update(user, "status", 5)
      }
    }
  }

  return
}

func (r *CommentsRepository) Package(post *models.Post) (err error) {
  contents := []map[string]interface{}{}

  comments, err := r.CommentsRepository.GetBySourceId(post.SourceId)
  if err != nil {
    return
  }

  hasImages := false
  for i, comment := range comments {
    var user *models.User
    user, err = r.UsersRepository.Get(comment.Uid)
    if err != nil {
      log.Println("comment user not exists", comment.CommentId, comment.Uid)
      continue
    }

    var file *os.File
    var info os.FileInfo
    crc32q := crc32.MakeTable(0xD5828281)
    timestamp := time.Now().Add(-15 * time.Minute).Unix()

    var photos []*models.CommentPhoto
    photos, err = r.CommentsRepository.GetPhotos(comment.CommentId, 0)

    var images []string
    for _, item := range photos {
      hash := sha1.Sum([]byte(item.Url))
      urlSha1 := hex.EncodeToString(hash[:])
      var photo *mediaModels.Photo
      photo, err = r.PhotosRepository.Get(item.Url, urlSha1)
      if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
          r.CommentsRepository.UpdatePhoto(item, "status", 2)
        }
        err = r.PhotosScraperRepository.Download(item.Url, urlSha1)
        if err != nil {
          log.Println("package comment photo error", err, comment.SourceId, comment.ReplyId, item.Url)
          continue
        }
        photo, err = r.PhotosRepository.Get(item.Url, urlSha1)
        if err != nil {
          log.Println("package comment photo error", err, comment.SourceId, comment.ReplyId, item.Url)
          continue
        }
      }

      c := crc32.Checksum([]byte(photo.Filehash), crc32q)
      src := fmt.Sprintf(
        "%s/photos/%d/%d/%s.%s",
        common.GetEnvString("SCRAPER_STORAGE_PATH"),
        c/233%50,
        c/89%50,
        photo.Filehash,
        photo.Extension,
      )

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

      dst = path.Join(dst, "comment", fmt.Sprintf("%v", i+1))

      isSynced := false
      dstPath := path.Join(dst, fmt.Sprintf("pic_%v.%s", item.PhotoId, photo.Extension))

      file, err = os.Open(dstPath)
      if err == nil {
        info, err = file.Stat()
        if err == nil {
          if info.Size() == photo.Size {
            log.Println("file sync has been finished", src, dstPath)
            if item.Status < 100 {
              isSynced = true
              r.PhotosRepository.Update(photo, "is_synced", true)
              r.CommentsRepository.UpdatePhoto(item, "status", 106)
            }
          }
        }
      }

      if !isSynced {
        log.Println("file sync begin", src, dstPath)

        os.Remove(dstPath)

        _, err = os.Open(fmt.Sprintf(src))
        if err != nil {
          if errors.Is(err, os.ErrNotExist) {
            log.Println("photo file not exists", src)
            if photo.UpdatedAt.Unix() < timestamp {
              r.PhotosRepository.Delete(photo)
              r.CommentsRepository.UpdatePhoto(item, "status", 2)
            }
          }
          continue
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
          if item.Status < 100 {
            r.PhotosRepository.Update(photo, "is_synced", true)
            r.CommentsRepository.UpdatePhoto(item, "status", 106)
          }
        }
      }

      images = append(images, fmt.Sprintf("%v/pic_%v.%v", i+1, item.PhotoId, photo.Extension))
    }

    if len(images) > 0 {
      log.Println("comments photos", comment.CommentId, len(images))
      hasImages = true
    }

    repliesContents := []map[string]interface{}{}
    var replies []*models.Comment
    replies, err = r.CommentsRepository.GetReplies(comment.CommentId)
    for j, reply := range replies {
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

      dst = path.Join(dst, "comment", fmt.Sprintf("%v", i+1), fmt.Sprintf("%v", j+1))

      var replyUser *models.User
      replyUser, err = r.UsersRepository.Get(reply.Uid)
      if err != nil {
        continue
      }

      photos, err = r.CommentsRepository.GetPhotos(reply.CommentId, reply.ReplyId)
      var replyImages []string
      for _, item := range photos {
        hash := sha1.Sum([]byte(item.Url))
        urlSha1 := hex.EncodeToString(hash[:])
        var photo *mediaModels.Photo
        photo, err = r.PhotosRepository.Get(item.Url, urlSha1)
        if err != nil {
          if errors.Is(err, gorm.ErrRecordNotFound) {
            r.CommentsRepository.UpdatePhoto(item, "status", 2)
          }
          err = r.PhotosScraperRepository.Download(item.Url, urlSha1)
          if err != nil {
            log.Println("package comment photo error", err, comment.SourceId, comment.ReplyId, item.Url)
            continue
          }
          photo, err = r.PhotosRepository.Get(item.Url, urlSha1)
          if err != nil {
            log.Println("package comment photo error", err, comment.SourceId, comment.ReplyId, item.Url)
            continue
          }
        }

        c := crc32.Checksum([]byte(photo.Filehash), crc32q)
        src := fmt.Sprintf(
          "%s/photos/%d/%d/%s.%s",
          common.GetEnvString("SCRAPER_STORAGE_PATH"),
          c/233%50,
          c/89%50,
          photo.Filehash,
          photo.Extension,
        )

        isSynced := false
        dstPath := path.Join(dst, fmt.Sprintf("pic_%v.%s", item.PhotoId, photo.Extension))

        file, err = os.Open(dstPath)
        if err == nil {
          info, err = file.Stat()
          if err == nil {
            if info.Size() == photo.Size {
              log.Println("file sync has been finished", src, dstPath)
              if item.Status < 100 {
                isSynced = true
                r.PhotosRepository.Update(photo, "is_synced", true)
                r.CommentsRepository.UpdatePhoto(item, "status", 106)
              }
            }
          }
        }

        if !isSynced {
          log.Println("file sync begin", src, dstPath)

          os.Remove(dstPath)

          _, err = os.Open(fmt.Sprintf(src))
          if err != nil {
            if errors.Is(err, os.ErrNotExist) {
              log.Println("photo file not exists", src)
              if photo.UpdatedAt.Unix() < timestamp {
                r.PhotosRepository.Delete(photo)
                r.CommentsRepository.UpdatePhoto(item, "status", 2)
              }
            }
            continue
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
            if item.Status < 100 {
              r.PhotosRepository.Update(photo, "is_synced", true)
              r.CommentsRepository.UpdatePhoto(item, "status", 106)
            }
          }
        }

        replyImages = append(replyImages, fmt.Sprintf("%v/%v/pic_%v.%v", i+1, j+1, item.PhotoId, photo.Extension))
      }

      if len(replyImages) > 0 {
        log.Println("comments replies photos", comment.CommentId, reply.CommentId, reply.ReplyId, len(replyImages))
        hasImages = true
      }

      repliesContents = append(repliesContents, map[string]interface{}{
        "userID":       reply.Uid,
        "userName":     replyUser.Nickname,
        "content":      reply.Content,
        "likeCount":    reply.LikesCount,
        "disLikeCount": reply.DislikesCount,
        "images":       replyImages,
        "createdAt":    reply.PublishedAt.Format("2006-01-02 15:04:05"),
        "children":     nil,
      })
    }

    contents = append(contents, map[string]interface{}{
      "userID":       comment.Uid,
      "userName":     user.Nickname,
      "content":      comment.Content,
      "likeCount":    comment.LikesCount,
      "disLikeCount": comment.DislikesCount,
      "images":       images,
      "createdAt":    comment.PublishedAt.Format("2006-01-02 15:04:05"),
      "children":     repliesContents,
    })
  }

  packagepath := fmt.Sprintf(
    "%s/j7tu/%v",
    common.GetEnvString("SCRAPER_STORAGE_PATH"),
    post.SourceId,
  )

  err = os.MkdirAll(packagepath, os.ModePerm)
  if err != nil {
    if strings.Contains(err.Error(), "not a directory") {
      os.Remove(packagepath)
    }
    return
  }

  file, err := os.Create(fmt.Sprintf("%s/comment.json", packagepath))
  if err != nil {
    return
  }
  defer file.Close()

  bf := bytes.NewBuffer([]byte{})
  encoder := json.NewEncoder(bf)
  encoder.SetIndent("", " ")
  encoder.SetEscapeHTML(false)
  encoder.Encode(contents)
  _, err = io.WriteString(file, bf.String())
  if err != nil {
    return
  }
  log.Println("package path", packagepath)

  if hasImages {
    log.Println("contains images", post.SourceId, post.Vol, post.Topic)
  }

  src := fmt.Sprintf("%v/j7tu/%v", common.GetEnvString("SCRAPER_STORAGE_PATH"), post.SourceId)

  target := path.Join(
    common.GetEnvString("S3FS_J7TU_STORAGE_PATH"),
    "data",
    fmt.Sprintf("%v", post.Vol),
  )

  if post.Topic == "图文" {
    target = path.Join(target, "cover")
  } else if post.Topic == "阅读" {
    target = path.Join(target, "fiction")
  } else {
    target = path.Join(target, "audio")
  }

  if _, err = os.Stat(path.Join(target, "comment.json")); err == nil {
    log.Println("comic comment.json check okay", post.SourceId)
    os.Remove(path.Join(target, "comment.json"))
  }

  err = common.Copy(path.Join(src, "comment.json"), path.Join(target, "comment.json"))
  if err == nil {
    log.Println("file copy finished", src, target)
  }

  return
}

func (r *CommentsRepository) Check(user *models.User) (err error) {
  var file *os.File
  var info os.FileInfo

  if user.Avatar != "" {
    hash := sha1.Sum([]byte(user.Avatar))
    urlSha1 := hex.EncodeToString(hash[:])
    var photo *mediaModels.Photo
    photo, err = r.PhotosRepository.Get(user.Avatar, urlSha1)
    if err != nil {
      if errors.Is(err, gorm.ErrRecordNotFound) {
        r.UsersRepository.Update(user, "status", 2)
      }
      log.Println("package posts cover error", user.Avatar)
      return
    }

    dst := path.Join(
      common.GetEnvString("SCRAPER_STORAGE_PATH"),
      "j7tu",
      "users",
    )

    dstPath := path.Join(dst, fmt.Sprintf("pic_%v.%s", user.Uid, photo.Extension))

    file, err = os.Open(dstPath)
    if err == nil {
      info, err = file.Stat()
      if err == nil {
        if info.Size() == photo.Size {
          log.Println("file sync has been finished", dstPath)
          if user.Status == 5 {
            r.PhotosRepository.Delete(photo)
            r.UsersRepository.Update(user, "status", 6)
          }
          return
        }
      }
      os.Remove(dstPath)
    }
  }

  return
}
