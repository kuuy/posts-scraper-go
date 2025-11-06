package g4es6wr

import (
  "bytes"
  "crypto/md5"
  "crypto/sha1"
  "crypto/sha256"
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

  "gorm.io/datatypes"
  "gorm.io/gorm"

  "scraper.local/posts/common"
  models "scraper.local/posts/models/g4es6wr"
  mediaModels "scraper.local/posts/models/g4es6wr/media"
  repositories "scraper.local/posts/repositories/g4es6wr"
  mediaRepositories "scraper.local/posts/repositories/g4es6wr/media"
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

  location := "https://api.xnerxpl.com/pwa.php/api/community/listPost"

  data := map[string]interface{}{
    "system_token": common.GetEnvString("G4ES6WR_TOKEN"),
    "oauth_id":     common.GetEnvString("G4ES6WR_OAUTH_ID"),
    "bundle_id":    "tips.yc.bs",
    "oauth_type":   "pwa",
    "version":      "4.7.0",
    "page":         current,
    "sort":         "new",
  }

  key := common.GetEnvString("G4ES6WR_AES_KEY")
  iv := common.GetEnvString("G4ES6WR_AES_IV")

  //log.Println("key", key, iv)

  timestamp := time.Now().Unix()

  plainText, _ := json.Marshal(data)
  cipherText, err := common.EncryptCFB(plainText, []byte(key), []byte(iv))
  cipherHex := fmt.Sprintf("%X", cipherText)

  content := fmt.Sprintf(
    "client=pwa&data=%v&timestamp=%vcc88ddc9357ff461e08f047aedee692b",
    cipherHex,
    timestamp,
  )
  //log.Println("content", content)
  sha1Hash := sha256.Sum256([]byte(content))
  sha1 := hex.EncodeToString(sha1Hash[:])

  md5Hash := md5.Sum([]byte(sha1))
  sign := hex.EncodeToString(md5Hash[:])

  payload := fmt.Sprintf(
    "client=pwa&timestamp=%v&data=%v&sign=%v",
    timestamp,
    cipherHex,
    sign,
  )
  //log.Println("payload", payload)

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

  body, _ := io.ReadAll(resp.Body)

  var result *ApiResponse
  json.Unmarshal(body, &result)
  if result.Code != 0 {
    err = errors.New(
      fmt.Sprintf(
        "api error: code[%d]",
        result.Code,
      ),
    )
    return
  }

  cipherData, _ := hex.DecodeString(result.Data)
  plainText, err = common.DecryptCFB(cipherData, []byte(key), []byte(iv))
  if err != nil {
    return
  }

  //log.Println("plainText", plainText)

  var listings *PostListingsResponse
  json.Unmarshal(plainText, &listings)

  if len(listings.Data.List) == 0 {
    err = errors.New(
      fmt.Sprintf(
        "empty list: [%v]",
        current,
      ),
    )
    return
  }

  for _, item := range listings.Data.List {
    tags := []string{}
    medias := []string{}
    photos := []string{}
    videos := []string{}
    var i, j int
    for _, media := range item.Medias {
      if media.Type == 1 {
        medias = append(medias, fmt.Sprintf("pic_%v", j))
        photos = append(photos, media.Url)
        i = i + 1
      }
      if media.Type == 2 {
        medias = append(medias, fmt.Sprintf("video_%v", j))
        videos = append(videos, media.Url)
        j = j + 1
      }
    }
    if item.User == nil {
      item.User = &UserItem{
        ID:       0,
        Nickname: "火星",
      }
    }
    post, err := r.PostsRepository.Get(item.ID)
    if errors.Is(err, gorm.ErrRecordNotFound) {
      r.PostsRepository.Create(
        item.ID,
        item.User.ID,
        item.User.Nickname,
        item.Topic.Name,
        item.Title,
        item.Content,
        item.Cover,
        medias,
        photos,
        videos,
        tags,
        0,
        item.LikesCount,
        item.CommentsCount,
        item.FavoritesCount,
        2,
      )
    } else {
      r.PostsRepository.Updates(post, map[string]interface{}{
        "topic":           item.Topic.Name,
        "title":           item.Title,
        "content":         item.Content,
        "cover":           item.Cover,
        "medias":          datatypes.NewJSONSlice(medias),
        "photos":          datatypes.NewJSONSlice(photos),
        "videos":          datatypes.NewJSONSlice(videos),
        "tags":            datatypes.NewJSONSlice(tags),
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

  location := "https://api.xnerxpl.com/pwa.php/api/community/post_detail_by_id"

  data := map[string]interface{}{
    "system_token": common.GetEnvString("G4ES6WR_TOKEN"),
    "oauth_id":     common.GetEnvString("G4ES6WR_OAUTH_ID"),
    "bundle_id":    "tips.yc.bs",
    "oauth_type":   "pwa",
    "version":      "4.7.0",
    "id":           sourceId,
  }

  key := common.GetEnvString("G4ES6WR_AES_KEY")
  iv := common.GetEnvString("G4ES6WR_AES_IV")

  //log.Println("key", key, iv)

  timestamp := time.Now().Unix()

  plainText, _ := json.Marshal(data)
  cipherText, err := common.EncryptCFB(plainText, []byte(key), []byte(iv))
  cipherHex := fmt.Sprintf("%X", cipherText)

  content := fmt.Sprintf(
    "client=pwa&data=%v&timestamp=%vcc88ddc9357ff461e08f047aedee692b",
    cipherHex,
    timestamp,
  )
  //log.Println("content", content)
  sha1Hash := sha256.Sum256([]byte(content))
  sha1 := hex.EncodeToString(sha1Hash[:])

  md5Hash := md5.Sum([]byte(sha1))
  sign := hex.EncodeToString(md5Hash[:])

  payload := fmt.Sprintf(
    "client=pwa&timestamp=%v&data=%v&sign=%v",
    timestamp,
    cipherHex,
    sign,
  )
  //log.Println("payload", payload)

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

  body, _ := io.ReadAll(resp.Body)

  var result *ApiResponse
  json.Unmarshal(body, &result)
  if result.Code != 0 {
    err = errors.New(
      fmt.Sprintf(
        "api error: code[%d]",
        result.Code,
      ),
    )
    return
  }

  cipherData, _ := hex.DecodeString(result.Data)
  plainText, err = common.DecryptCFB(cipherData, []byte(key), []byte(iv))
  if err != nil {
    return
  }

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

  if info.User == nil {
    info.User = &UserItem{
      ID:       0,
      Nickname: "火星",
    }
  }

  tags := []string{}
  medias := []string{}
  photos := []string{}
  videos := []string{}
  var i, j int
  for _, media := range info.Medias {
    if media.Type == 1 {
      medias = append(medias, fmt.Sprintf("pic_%v", i))
      photos = append(photos, media.Url)
      i = i + 1
    }
    if media.Type == 2 {
      medias = append(medias, fmt.Sprintf("video_%v", j))
      videos = append(videos, media.Url)
      j = j + 1
    }
  }

  post, err := r.PostsRepository.Get(info.ID)
  if errors.Is(err, gorm.ErrRecordNotFound) {
    r.PostsRepository.Create(
      info.ID,
      info.User.ID,
      info.User.Nickname,
      info.Topic.Name,
      info.Title,
      info.Content,
      info.Cover,
      medias,
      photos,
      videos,
      tags,
      0,
      info.LikesCount,
      info.CommentsCount,
      info.FavoritesCount,
      2,
    )
  } else {
    values := map[string]interface{}{
      "title":           info.Title,
      "content":         info.Content,
      "cover":           info.Cover,
      "medias":          datatypes.NewJSONSlice(medias),
      "photos":          datatypes.NewJSONSlice(photos),
      "videos":          datatypes.NewJSONSlice(videos),
      "tags":            datatypes.NewJSONSlice(tags),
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
    "%s/g4es6wr/%v",
    common.GetEnvString("SCRAPER_STORAGE_PATH"),
    post.SourceId,
  )

  err = os.MkdirAll(packagepath, os.ModePerm)
  if err != nil {
    if strings.Contains(err.Error(), "not a directory") {
      r.PostsRepository.Update(post, "status", 2)
      os.Remove(packagepath)
    }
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

  var photos = map[string]string{}
  for i, url := range post.Photos {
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
    key := fmt.Sprintf("pic_%v", i)
    photos[key] = fmt.Sprintf("%v.%v", key, photo.Extension)
  }

  var videos = map[string]string{}
  for i, url := range post.Videos {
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
    key := fmt.Sprintf("video_%v", i)
    videos[key] = fmt.Sprintf("%v.%v", key, video.Extension)
  }

  dst, err := os.Create(fmt.Sprintf("%s/detail.json", packagepath))
  if err != nil {
    return
  }
  defer dst.Close()

  medias := []string{}
  for _, media := range post.Medias {
    if strings.HasPrefix(media, "pic_") {
      if val, ok := photos[media]; ok {
        medias = append(medias, val)
      }
    }
    if strings.HasPrefix(media, "video_") {
      if val, ok := videos[media]; ok {
        medias = append(medias, val)
      }
    }
  }

  detail := map[string]interface{}{
    "id":              post.SourceId,
    "author":          post.Author,
    "topic":           post.Topic,
    "title":           post.Title,
    "content":         post.Content,
    "medias":          medias,
    "tags":            []string{post.Topic},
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

func (r *PostsRepository) Fix(post *models.Post) (err error) {
  packagepath := fmt.Sprintf(
    "/data/s3jp/posts/g4es6wr/%v",
    post.SourceId,
  )

  err = os.MkdirAll(packagepath, os.ModePerm)
  if err != nil {
    if strings.Contains(err.Error(), "not a directory") {
      r.PostsRepository.Update(post, "status", 207)
      os.Remove(packagepath)
    }
    return
  }

  dst, err := os.Create(fmt.Sprintf("%s/detail.json", packagepath))
  if err != nil {
    return
  }
  defer dst.Close()

  detail := map[string]interface{}{
    "id":              post.SourceId,
    "author":          post.Author,
    "topic":           post.Topic,
    "title":           post.Title,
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
  src := fmt.Sprintf("%v/g4es6wr/%v", common.GetEnvString("SCRAPER_STORAGE_PATH"), post.SourceId)
  dst := fmt.Sprintf("%v/g4es6wr/%v", common.GetEnvString("S3FS_STORAGE_PATH"), post.SourceId)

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

func (r *PostsRepository) Check(post *models.Post) (err error) {
  dst := fmt.Sprintf("%v/g4es6wr/%v", common.GetEnvString("S3FS_STORAGE_PATH"), post.SourceId)

  if _, err = os.Stat(path.Join(dst, "detail.json")); err == nil {
    log.Println("post detail.json check okay", post.SourceId)
  } else if errors.Is(err, os.ErrNotExist) {
    r.PostsRepository.Update(post, "status", 22)
    return
  }

  if post.Cover != "" {
    hash := sha1.Sum([]byte(post.Cover))
    urlSha1 := hex.EncodeToString(hash[:])
    var photo *mediaModels.Photo
    photo, err = r.PhotosRepository.Get(post.Cover, urlSha1)
    if err != nil {
      if errors.Is(err, gorm.ErrRecordNotFound) {
        r.PostsRepository.Update(post, "status", 22)
      }
      log.Println("package posts cover error", post.Cover)
      return
    }
    var info os.FileInfo
    if info, err = os.Stat(path.Join(dst, fmt.Sprintf("cover.%s", photo.Extension))); err == nil {
      if info.Size() != photo.Size {
        err = errors.New(fmt.Sprintf("post[%v] cover size not match", post.SourceId))
        r.PostsRepository.Update(post, "status", 22)
        return
      }
      log.Println("post cover check okay", post.SourceId)
    } else if errors.Is(err, os.ErrNotExist) {
      r.PostsRepository.Update(post, "status", 22)
      return
    }
  }

  isFailed := false

  for i, url := range post.Photos {
    hash := sha1.Sum([]byte(url))
    urlSha1 := hex.EncodeToString(hash[:])
    var photo *mediaModels.Photo
    photo, err = r.PhotosRepository.Get(url, urlSha1)
    if err != nil {
      if errors.Is(err, gorm.ErrRecordNotFound) {
        isFailed = true
      }
      log.Println("package posts photo error", url)
      continue
    }
    var info os.FileInfo
    if info, err = os.Stat(path.Join(dst, fmt.Sprintf("pic_%v.%v", i, photo.Extension))); err == nil {
      if info.Size() != photo.Size {
        err = errors.New(fmt.Sprintf("post[%v] cover size not match", post.SourceId))
        r.PhotosRepository.Delete(photo)
        isFailed = true
        continue
      }
      log.Println("post photo check okay", post.SourceId)
    } else if errors.Is(err, os.ErrNotExist) {
      log.Println("package posts photo not exists", url)
      r.PhotosRepository.Delete(photo)
      isFailed = true
      return
    }
  }

  for i, url := range post.Videos {
    hash := sha1.Sum([]byte(url))
    urlSha1 := hex.EncodeToString(hash[:])
    var video *mediaModels.Video
    video, err = r.VideosRepository.Get(url, urlSha1)
    if err != nil {
      if errors.Is(err, gorm.ErrRecordNotFound) {
        isFailed = true
      }
      log.Println("package posts video error", url)
      continue
    }
    var info os.FileInfo
    if info, err = os.Stat(path.Join(dst, fmt.Sprintf("video_%v.%v", i, video.Extension))); err == nil {
      if info.Size() != video.Size {
        err = errors.New(fmt.Sprintf("post[%v] video size not match", post.SourceId))
        r.VideosRepository.Delete(video)
        isFailed = true
        continue
      }
      log.Println("movie video check okay", post.SourceId)
    } else if errors.Is(err, os.ErrNotExist) {
      log.Println("package posts video not exists", url)
      r.VideosRepository.Delete(video)
      isFailed = true
      continue
    }
  }

  if isFailed {
    r.PostsRepository.Update(post, "status", 22)
  } else {
    r.PostsRepository.Update(post, "status", 100+post.Status)
    log.Println("post check okay", post.SourceId)
  }

  return
}
