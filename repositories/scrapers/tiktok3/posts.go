package tiktok3

import (
  "bytes"
  "crypto/md5"
  "crypto/sha1"
  "crypto/sha256"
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
  "strings"
  "time"

  "gorm.io/datatypes"
  "gorm.io/gorm"

  "scraper.local/posts/common"
  models "scraper.local/posts/models/tiktok3"
  mediaModels "scraper.local/posts/models/tiktok3/media"
  repositories "scraper.local/posts/repositories/tiktok3"
  mediaRepositories "scraper.local/posts/repositories/tiktok3/media"
)

type PostsRepository struct {
  Db               *gorm.DB
  PhotosRepository *mediaRepositories.PhotosRepository
  VideosRepository *mediaRepositories.VideosRepository
  PostsRepository  *repositories.PostsRepository
}

func (r *PostsRepository) Listings(current int) (err error) {
  tr := &http.Transport{
    DisableKeepAlives: true,
    DialContext:       (&net.Dialer{}).DialContext,
  }

  httpClient := &http.Client{
    Transport: tr,
    Timeout:   time.Duration(15) * time.Second,
  }

  headers := map[string]string{
    "Content-Type":       "application/x-www-form-urlencoded;charset=utf-8",
    "User-Agent":         "Mozilla/5.0 (iPhone; CPU iPhone OS 17_2_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.2 Mobile/15E148 Safari/604.1",
    "sec-ch-ua":          "Not_A Brand\";v=\"8\", \"Chromium\";v=\"120\", \"Google Chrome\";v=\"120\"",
    "sec-ch-ua-mobile":   "?1",
    "sec-ch-ua-platform": "Android",
    "sec-fetch-mode":     "cors",
    "sec-fetch-dest":     "empty",
    "sec-fetch-site":     "cross-site",
  }

  location := "https://api2.uhqechyr.com/api.php/api/community/list_post"

  data := map[string]interface{}{
    //"token":      common.GetEnvString("TIKTOK3_TOKEN"),
    "oauth_id":   common.GetEnvString("TIKTOK3_OAUTH_ID"),
    "bundle_id":  "com.tiktok.cc.org",
    "oauth_type": "web",
    "version":    "2.4.3",
    "language":   "zh",
    "via":        "pwa",
    "tag":        "recommend",
    "p_type":     0,
    "cat_id":     9,
  }

  data["page"] = current
  data["limit"] = 30

  key := common.GetEnvString("TIKTOK3_AES_KEY")
  iv := common.GetEnvString("TIKTOK3_AES_IV")

  timestamp := time.Now().Unix()

  plainText, _ := json.Marshal(data)
  cipherText, err := common.EncryptAES128(plainText, []byte(key), []byte(iv))
  cipherBase64 := base64.StdEncoding.EncodeToString(cipherText)

  content := fmt.Sprintf(
    "data=%v&timestamp=%v%v",
    cipherBase64,
    timestamp,
    key,
  )
  sha1Hash := sha256.Sum256([]byte(content))
  sha1 := hex.EncodeToString(sha1Hash[:])

  md5Hash := md5.Sum([]byte(sha1))
  sign := hex.EncodeToString(md5Hash[:])

  payload := fmt.Sprintf(
    "timestamp=%v&data=%v&sign=%v",
    timestamp,
    cipherBase64,
    sign,
  )

  log.Println("payload", payload)

  req, _ := http.NewRequest("POST", location, bytes.NewBufferString(payload))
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

  var result *ApiResponse
  json.NewDecoder(resp.Body).Decode(&result)
  if result.ErrorCode != 0 {
    err = errors.New(
      fmt.Sprintf(
        "api error: code[%d]",
        result.ErrorCode,
      ),
    )
    return
  }
  cipherText, _ = base64.StdEncoding.DecodeString(result.Data)
  plainText, err = common.DecryptAES128(cipherText, []byte(key), []byte(iv))
  if err != nil {
    return
  }
  log.Println("plain text", string(plainText))

  var listings *PostListingsResponse
  json.Unmarshal(plainText, &listings)

  for _, item := range listings.Data.List {
    tags := []string{}
    for _, tag := range item.Tags {
      tags = append(tags, tag.Title)
    }
    photos := []string{}
    videos := []string{}
    for _, entity := range item.Media {
      if entity.Type == 1 {
        if entity.FullUrl == "" {
          photos = append(photos, entity.Url)
        } else {
          photos = append(photos, entity.FullUrl)
        }
      }
      if entity.Type == 2 {
        if entity.FullUrl == "" {
          videos = append(videos, entity.Url)
        } else {
          videos = append(videos, entity.FullUrl)
        }
      }
    }
    post, err := r.PostsRepository.Get(item.ID)
    if errors.Is(err, gorm.ErrRecordNotFound) {
      r.PostsRepository.Create(
        item.ID,
        item.User.ID,
        item.User.Nickname,
        item.Content,
        photos,
        videos,
        tags,
        item.ViewsCount,
        item.LikesCount,
        item.CommentsCount,
        item.FavoritesCount,
        0,
      )
    } else {
      r.PostsRepository.Updates(post, map[string]interface{}{
        "content":         item.Content,
        "photos":          datatypes.NewJSONSlice(photos),
        "videos":          datatypes.NewJSONSlice(videos),
        "tags":            datatypes.NewJSONSlice(tags),
        "views_count":     item.ViewsCount,
        "likes_count":     item.LikesCount,
        "comments_count":  item.CommentsCount,
        "favorites_count": item.FavoritesCount,
      })
    }
    log.Println("item", item)
  }

  return
}

func (r *PostsRepository) Detail(sourceId int64) (err error) {
  tr := &http.Transport{
    DisableKeepAlives: true,
    DialContext:       (&net.Dialer{}).DialContext,
  }

  httpClient := &http.Client{
    Transport: tr,
    Timeout:   time.Duration(15) * time.Second,
  }

  headers := map[string]string{
    "Content-Type":       "application/x-www-form-urlencoded;charset=utf-8",
    "User-Agent":         "Mozilla/5.0 (iPhone; CPU iPhone OS 17_2_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.2 Mobile/15E148 Safari/604.1",
    "sec-ch-ua":          "Not_A Brand\";v=\"8\", \"Chromium\";v=\"120\", \"Google Chrome\";v=\"120\"",
    "sec-ch-ua-mobile":   "?1",
    "sec-ch-ua-platform": "Android",
    "sec-fetch-mode":     "cors",
    "sec-fetch-dest":     "empty",
    "sec-fetch-site":     "cross-site",
  }

  location := "https://api2.uhqechyr.com/api.php/api/community/post_detail"

  data := map[string]interface{}{
    "token":      common.GetEnvString("TIKTOK3_TOKEN"),
    "oauth_id":   common.GetEnvString("TIKTOK3_OAUTH_ID"),
    "bundle_id":  "com.tiktok.cc.org",
    "oauth_type": "web",
    "version":    "2.4.3",
    "language":   "zh",
    "via":        "pwa",
    "id":         sourceId,
  }

  if data["token"] == "" {
    delete(data, "token")
  }

  key := common.GetEnvString("TIKTOK3_AES_KEY")
  iv := common.GetEnvString("TIKTOK3_AES_IV")

  timestamp := time.Now().Unix()

  plainText, _ := json.Marshal(data)
  cipherText, err := common.EncryptAES128(plainText, []byte(key), []byte(iv))
  cipherBase64 := base64.StdEncoding.EncodeToString(cipherText)

  content := fmt.Sprintf(
    "data=%v&timestamp=%v%v",
    cipherBase64,
    timestamp,
    key,
  )
  sha1Hash := sha256.Sum256([]byte(content))
  sha1 := hex.EncodeToString(sha1Hash[:])

  md5Hash := md5.Sum([]byte(sha1))
  sign := hex.EncodeToString(md5Hash[:])

  payload := fmt.Sprintf(
    "timestamp=%v&data=%v&sign=%v",
    timestamp,
    cipherBase64,
    sign,
  )

  req, _ := http.NewRequest("POST", location, bytes.NewBufferString(payload))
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

  var result *ApiResponse
  json.NewDecoder(resp.Body).Decode(&result)
  if result.ErrorCode != 0 {
    err = errors.New(
      fmt.Sprintf(
        "api error: code[%d]",
        result.ErrorCode,
      ),
    )
    return
  }
  cipherText, _ = base64.StdEncoding.DecodeString(result.Data)
  plainText, err = common.DecryptAES128(cipherText, []byte(key), []byte(iv))
  if err != nil {
    return
  }
  log.Println("plain text", string(plainText))

  var detail *PostDetailResponse
  json.Unmarshal(plainText, &detail)

  if detail.Data == nil {
    post, _ := r.PostsRepository.Get(sourceId)
    if post.SourceId == sourceId {
      r.PostsRepository.Update(post, "status", 4)
    }
    return
  }

  info := detail.Data.Row
  log.Println("info", info)

  tags := []string{}
  for _, tag := range info.Tags {
    tags = append(tags, tag.Title)
  }
  photos := []string{}
  videos := []string{}
  for _, entity := range info.Media {
    if entity.Type == 1 {
      if entity.FullUrl == "" {
        photos = append(photos, entity.Url)
      } else {
        photos = append(photos, entity.FullUrl)
      }
    }
    if entity.Type == 2 {
      if entity.FullUrl == "" {
        videos = append(videos, entity.Url)
      } else {
        videos = append(videos, entity.FullUrl)
      }
    }
  }

  post, err := r.PostsRepository.Get(info.ID)
  if errors.Is(err, gorm.ErrRecordNotFound) {
    r.PostsRepository.Create(
      info.ID,
      info.User.ID,
      info.User.Nickname,
      info.Content,
      photos,
      videos,
      tags,
      info.ViewsCount,
      info.LikesCount,
      info.CommentsCount,
      info.FavoritesCount,
      2,
    )
  } else {
    values := map[string]interface{}{
      "content":         info.Content,
      "photos":          datatypes.NewJSONSlice(photos),
      "videos":          datatypes.NewJSONSlice(videos),
      "tags":            datatypes.NewJSONSlice(tags),
      "views_count":     info.ViewsCount,
      "likes_count":     info.LikesCount,
      "comments_count":  info.CommentsCount,
      "favorites_count": info.FavoritesCount,
    }
    if post.Status == 0 {
      values["status"] = 2
    }
    r.PostsRepository.Updates(post, values)
  }
  log.Println("post", info, info.CommentsCount)

  return
}

func (r *PostsRepository) Package(post *models.Post) (err error) {
  packagepath := fmt.Sprintf(
    "%s/tiktok3/%v",
    common.GetEnvString("SCRAPER_STORAGE_PATH"),
    post.SourceId,
  )

  err = os.MkdirAll(packagepath, os.ModePerm)
  if err != nil {
    return
  }

  if post.Cover != "" {
    hash := sha1.Sum([]byte(post.Cover))
    urlSha1 := hex.EncodeToString(hash[:])
    var photo *mediaModels.Photo
    photo, err = r.PhotosRepository.Get(post.Cover, urlSha1)
    if err != nil {
      if errors.Is(err, gorm.ErrRecordNotFound) {
        r.PostsRepository.Update(post, "status", 2)
      }
      log.Println("package posts cover error", post.Cover)
      return
    }

    if photo.IsSynced != true {
      log.Println("waiting for photo syncing", photo.Url, photo.Node)
      return
    }
  }

  for _, url := range post.Photos {
    hash := sha1.Sum([]byte(url))
    urlSha1 := hex.EncodeToString(hash[:])
    var photo *mediaModels.Photo
    photo, err = r.PhotosRepository.Get(url, urlSha1)
    if err != nil {
      if errors.Is(err, gorm.ErrRecordNotFound) {
        r.PostsRepository.Update(post, "status", 2)
      }
      log.Println("package posts cover error", post.Cover)
      return
    }

    if photo.IsSynced != true {
      log.Println("waiting for photo syncing", photo.Url, photo.Node)
      return
    }
  }

  for _, url := range post.Videos {
    hash := sha1.Sum([]byte(url))
    urlSha1 := hex.EncodeToString(hash[:])
    var video *mediaModels.Video
    video, err = r.VideosRepository.Get(url, urlSha1)
    if err != nil {
      if errors.Is(err, gorm.ErrRecordNotFound) {
        r.PostsRepository.Update(post, "status", 2)
      }
      log.Println("package posts cover error", post.Cover)
      return
    }

    if video.IsSynced != true {
      log.Println("waiting for photo syncing", video.Url, video.Node)
      return
    }
  }

  dst, err := os.Create(fmt.Sprintf("%s/detail.json", packagepath))
  if err != nil {
    return
  }
  defer dst.Close()

  detail := map[string]interface{}{
    "id":              post.SourceId,
    "author":          post.Author,
    "content":         post.Content,
    "tags":            post.Tags,
    "views_count":     post.ViewsCount,
    "likes_count":     post.LikesCount,
    "comments_count":  post.CommentsCount,
    "favorites_count": post.FavoritesCount,
  }
  content, _ := json.MarshalIndent(detail, "", " ")
  _, err = io.WriteString(dst, string(content))
  if err != nil {
    return
  }
  log.Println("package path", packagepath)

  if post.Status == 3 {
    r.PostsRepository.Update(post, "status", 5)
  }

  return
}

func (r *PostsRepository) Clean(post *models.Post) (err error) {
  log.Println("post", post)

  crc32q := crc32.MakeTable(0xD5828281)

  hash := sha1.Sum([]byte(post.Cover))
  urlSha1 := hex.EncodeToString(hash[:])
  photo, err := r.PhotosRepository.Get(post.Cover, urlSha1)
  if errors.Is(err, gorm.ErrRecordNotFound) {
    err = nil
  } else if err != nil {
    return
  } else {
    c := crc32.Checksum([]byte(photo.Filehash), crc32q)
    localpath := fmt.Sprintf(
      "%s/photos/%d/%d/%s.%s",
      common.GetEnvString("SCRAPER_STORAGE_PATH"),
      c/233%50,
      c/89%50,
      photo.Filehash,
      photo.Extension,
    )
    if _, err = os.Stat(localpath); errors.Is(err, os.ErrNotExist) {
      err = nil
    } else {
      os.Remove(localpath)
      r.PhotosRepository.Delete(photo)
    }
  }

  for i, url := range post.Photos {
    hash = sha1.Sum([]byte(url))
    urlSha1 = hex.EncodeToString(hash[:])
    photo, err = r.PhotosRepository.Get(url, urlSha1)
    if errors.Is(err, gorm.ErrRecordNotFound) {
      err = nil
    } else if err != nil {
      return
    } else {
      c := crc32.Checksum([]byte(photo.Filehash), crc32q)
      localpath := fmt.Sprintf(
        "%s/photos/%d/%d/%s.%s",
        common.GetEnvString("SCRAPER_STORAGE_PATH"),
        c/233%50,
        c/89%50,
        photo.Filehash,
        photo.Extension,
      )
      if _, err = os.Stat(localpath); errors.Is(err, os.ErrNotExist) {
        err = nil
      } else {
        os.Remove(localpath)
        r.PhotosRepository.Delete(photo)
      }
      log.Println("photo", i, localpath)
    }
  }

  return
}

func (r *PostsRepository) Sync(post *models.Post) (err error) {
  src := fmt.Sprintf("%v/tiktok3/%v", common.GetEnvString("SCRAPER_STORAGE_PATH"), post.SourceId)
  dst := fmt.Sprintf("%v/tiktok3/%v", common.GetEnvString("S3FS_STORAGE_PATH"), post.SourceId)

  if _, err = os.Stat(src); err != nil {
    if err != nil {
      if errors.Is(err, os.ErrNotExist) {
        log.Println("post package is empty", post.SourceId)
        r.PostsRepository.Update(post, "status", 2)
      } else if strings.HasSuffix(err.Error(), "no such file or directory") {
        r.PostsRepository.Update(post, "status", 2)
      }
      return
    }
  }

  common.Rsync(src, dst)

  entries, err := os.ReadDir(src)
  if err != nil {
    log.Fatal(err)
  }

  if len(entries) == 0 {
    err = os.RemoveAll(src)
    if err == nil {
      //err = os.Symlink(dst, src)
    }
  }
  log.Println("src", src, dst, entries)

  return
}
