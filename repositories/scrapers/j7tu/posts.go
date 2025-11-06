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
  "golang.org/x/net/html"
  "hash/crc32"
  "io"
  "log"
  "net"
  "net/http"
  "os"
  "path"
  "regexp"
  "strings"
  "time"

  "github.com/PuerkitoBio/goquery"
  "gorm.io/datatypes"
  "gorm.io/gorm"

  "scraper.local/posts/common"
  models "scraper.local/posts/models/j7tu"
  mediaModels "scraper.local/posts/models/j7tu/media"
  repositories "scraper.local/posts/repositories/j7tu"
  mediaRepositories "scraper.local/posts/repositories/j7tu/media"
)

type PostsRepository struct {
  Db               *gorm.DB
  PhotosRepository *mediaRepositories.PhotosRepository
  AudiosRepository *mediaRepositories.AudiosRepository
  VideosRepository *mediaRepositories.VideosRepository
  PostsRepository  *repositories.PostsRepository
}

func (r *PostsRepository) Day(keyword string) (err error) {
  tr := &http.Transport{
    DisableKeepAlives: true,
    DialContext:       (&net.Dialer{}).DialContext,
  }

  httpClient := &http.Client{
    Transport: tr,
    Timeout:   time.Duration(15) * time.Second,
  }

  timestamp := time.Now().Unix()

  headers := map[string]string{
    "Content-Type":       "application/x-www-form-urlencoded;charset=utf-8",
    "User-Agent":         "Dalvik/2.1.0 (Linux; U; Android 11; RMX3241 Build/RP1A.200720.011)",
    "sec-ch-ua":          "Not_A Brand\";v=\"8\", \"Chromium\";v=\"120\", \"Google Chrome\";v=\"120\"",
    "sec-ch-ua-mobile":   "?0",
    "sec-ch-ua-platform": "Linux",
    "sec-fetch-mode":     "cors",
    "sec-fetch-dest":     "empty",
    "sec-fetch-site":     "cross-site",
    "Ip":                 "0.0.0.0",
    "Token":              common.GetEnvString("J7TU_TOKEN"),
    "Uuid":               common.GetEnvString("J7TU_UUID"),
    "User-Key":           "",
    "Platform":           "3",
    "Sign":               "",
    "App-Version":        common.GetEnvString("J7TU_VERSION"),
    "Timestamp":          fmt.Sprint(timestamp),
  }

  location := fmt.Sprintf("%v/v2.5/article/day", common.GetEnvString("J7TU_API_URL"))

  payload := fmt.Sprintf(
    "published_at=%v",
    keyword,
  )

  key := common.GetEnvString("J7TU_AES_KEY")
  iv := common.GetEnvString("J7TU_AES_IV")

  cipherText, err := common.EncryptAES128([]byte(payload), []byte(key), []byte(iv))
  cipherBase64 := base64.StdEncoding.EncodeToString(cipherText)

  content := fmt.Sprintf(
    "0.0.0.0.3.%v.%v.%v",
    timestamp,
    "",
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

  var listings *PostDayResponse
  json.Unmarshal(body, &listings)

  for _, item := range listings.Data.List {
    if strings.HasPrefix(item.Cover, "/") {
      item.Cover = fmt.Sprintf("https://jmtp.whtrny.com%v", item.Cover)
    }

    tags := []string{}
    photos := []string{}
    audios := []string{}
    videos := []string{}

    publishedAt := time.Now()

    topic := ""
    status := 0
    if item.ModelId == 1 {
      topic = "图文"
      continue
    } else if item.ModelId == 2 {
      topic = "阅读"
    } else if item.ModelId == 5 {
      topic = "电台"
      continue
    } else {
      continue
    }

    post, err := r.PostsRepository.Get(item.ID)
    if errors.Is(err, gorm.ErrRecordNotFound) {
      r.PostsRepository.Create(
        item.ID,
        item.Author,
        topic,
        item.Title,
        "",
        item.Cover,
        photos,
        audios,
        videos,
        tags,
        0,
        item.LikesCount,
        item.CommentsCount,
        item.CollectionsCount,
        publishedAt,
        status,
      )
    } else {
      values := map[string]interface{}{
        "title":             item.Title,
        "cover":             item.Cover,
        "views_count":       item.ViewsCount,
        "likes_count":       item.LikesCount,
        "collections_count": item.CollectionsCount,
        "comments_count":    item.CommentsCount,
        "replies_count":     item.RepliesCount,
      }
      if post.Topic == "" {
        values["topic"] = topic
      }
      if post.Status == 44 {
        values["status"] = 0
      }
      r.PostsRepository.Updates(post, values)
    }
    log.Println("item", item)
  }

  return
}

func (r *PostsRepository) Listings(kind int, keyword string, current int) (err error) {
  tr := &http.Transport{
    DisableKeepAlives: true,
    DialContext:       (&net.Dialer{}).DialContext,
  }

  httpClient := &http.Client{
    Transport: tr,
    Timeout:   time.Duration(15) * time.Second,
  }

  timestamp := time.Now().Unix()

  headers := map[string]string{
    "Content-Type":       "application/x-www-form-urlencoded;charset=utf-8",
    "User-Agent":         "Dalvik/2.1.0 (Linux; U; Android 11; RMX3241 Build/RP1A.200720.011)",
    "sec-ch-ua":          "Not_A Brand\";v=\"8\", \"Chromium\";v=\"120\", \"Google Chrome\";v=\"120\"",
    "sec-ch-ua-mobile":   "?0",
    "sec-ch-ua-platform": "Linux",
    "sec-fetch-mode":     "cors",
    "sec-fetch-dest":     "empty",
    "sec-fetch-site":     "cross-site",
    "Ip":                 "0.0.0.0",
    "Token":              common.GetEnvString("J7TU_TOKEN"),
    "Uuid":               common.GetEnvString("J7TU_UUID"),
    "User-Key":           "",
    "Platform":           "3",
    "Sign":               "",
    "App-Version":        common.GetEnvString("J7TU_VERSION"),
    "Timestamp":          fmt.Sprint(timestamp),
  }

  location := fmt.Sprintf("%v/v2.5/article/discovery", common.GetEnvString("J7TU_API_URL"))

  payload := fmt.Sprintf(
    "model_id=%v&published_at=%v&page=%v&size=30&sort=published_at",
    kind,
    keyword,
    current,
  )

  key := common.GetEnvString("J7TU_AES_KEY")
  iv := common.GetEnvString("J7TU_AES_IV")

  cipherText, err := common.EncryptAES128([]byte(payload), []byte(key), []byte(iv))
  cipherBase64 := base64.StdEncoding.EncodeToString(cipherText)

  content := fmt.Sprintf(
    "0.0.0.0.3.%v.%v.%v",
    timestamp,
    "",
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

  var listings *PostListingsResponse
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

  topic := ""
  if kind == 1 {
    topic = "图文"
  } else if kind == 2 {
    topic = "阅读"
  } else if kind == 5 {
    topic = "电台"
  }

  for _, item := range listings.Data {
    if strings.HasPrefix(item.Cover, "/") {
      item.Cover = fmt.Sprintf("https://jmtp.whtrny.com%v", item.Cover)
    }

    if strings.HasPrefix(item.Audio, "/") {
      item.Audio = fmt.Sprintf("https://vd.789b2d7.com%v", item.Audio)
    }

    tags := []string{}
    photos := []string{}
    audios := []string{}
    videos := []string{}

    if strings.HasSuffix(item.Audio, "mp3") {
      audios = append(audios, item.Audio)
    }

    if len(item.Tags) > 0 {
      tags = item.Tags
    }

    publishedAt := time.Now()

    post, err := r.PostsRepository.Get(item.ID)
    if errors.Is(err, gorm.ErrRecordNotFound) {
      r.PostsRepository.Create(
        item.ID,
        item.Author,
        topic,
        item.Title,
        item.Content,
        item.Cover,
        photos,
        audios,
        videos,
        tags,
        0,
        item.LikesCount,
        item.CommentsCount,
        item.CollectionsCount,
        publishedAt,
        0,
      )
    } else {
      values := map[string]interface{}{
        "title":             item.Title,
        "cover":             item.Cover,
        "tags":              datatypes.NewJSONSlice(tags),
        "views_count":       item.ViewsCount,
        "likes_count":       item.LikesCount,
        "collections_count": item.CollectionsCount,
        "comments_count":    item.CommentsCount,
        "replies_count":     item.RepliesCount,
      }
      if post.Topic == "" {
        values["topic"] = topic
      }
      r.PostsRepository.Updates(post, values)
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

  timestamp := time.Now().Unix()

  headers := map[string]string{
    "Content-Type":       "application/x-www-form-urlencoded;charset=utf-8",
    "User-Agent":         "Dalvik/2.1.0 (Linux; U; Android 11; RMX3241 Build/RP1A.200720.011)",
    "sec-ch-ua":          "Not_A Brand\";v=\"8\", \"Chromium\";v=\"120\", \"Google Chrome\";v=\"120\"",
    "sec-ch-ua-mobile":   "?0",
    "sec-ch-ua-platform": "Linux",
    "sec-fetch-mode":     "cors",
    "sec-fetch-dest":     "empty",
    "sec-fetch-site":     "cross-site",
    "Ip":                 "0.0.0.0",
    "Token":              common.GetEnvString("J7TU_TOKEN"),
    "Uuid":               common.GetEnvString("J7TU_UUID"),
    "User-Key":           "",
    "Platform":           "3",
    "Sign":               "",
    "App-Version":        common.GetEnvString("J7TU_VERSION"),
    "Timestamp":          fmt.Sprint(timestamp),
  }

  location := fmt.Sprintf("%v/v2.5/article/detail", common.GetEnvString("J7TU_API_URL"))

  payload := fmt.Sprintf("id=%v", sourceId)

  key := common.GetEnvString("J7TU_AES_KEY")
  iv := common.GetEnvString("J7TU_AES_IV")

  cipherText, err := common.EncryptAES128([]byte(payload), []byte(key), []byte(iv))
  cipherBase64 := base64.StdEncoding.EncodeToString(cipherText)

  content := fmt.Sprintf(
    "0.0.0.0.3.%v.%v.%v",
    timestamp,
    "",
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

  if !strings.Contains(string(body), `"Code"`) && !strings.Contains(string(body), `"code"`) {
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

  var detail *PostDetailResponse
  json.Unmarshal(body, &detail)

  if detail.Data == nil {
    post, _ := r.PostsRepository.Get(sourceId)
    if post.SourceId == sourceId {
      r.PostsRepository.Update(post, "status", 4)
    }
    return
  }

  info := detail.Data

  if strings.HasPrefix(info.Cover, "/") {
    info.Cover = fmt.Sprintf("https://jmtp.whtrny.com%v", info.Cover)
  }

  tags := []string{}
  if len(info.Tags) > 0 {
    tags = info.Tags
  }

  if info.Content == "" {
    info.Content = info.Intro
  }

  doc, err := goquery.NewDocumentFromReader(strings.NewReader(info.Content))
  if err != nil {
    return
  }

  photos := []string{}
  doc.Find("img").Each(func(i int, s *goquery.Selection) {
    photo, _ := s.Attr("src")
    photo = common.StripQuery(photo)
    photo = strings.ReplaceAll(photo, "////", "//")
    if strings.HasPrefix(photo, "/") {
      photo = fmt.Sprintf("https://jmtp.whtrny.com%v", photo)
    }
    //s.SetAttr("src", fmt.Sprintf("%v", photo))
    //s.SetText(fmt.Sprintf("{<%v>}", photo))
    s.ReplaceWithNodes(&html.Node{
      Type: html.TextNode,
      Data: fmt.Sprintf("{<%v>}", photo),
    })
    //s.SetAttr("src", fmt.Sprintf("%v", photo))
    photos = append(photos, strings.TrimSpace(photo))
  })
  info.Content = doc.Text()
  //info.Content, _ = doc.Find("body").Html()

  log.Println("content", info.Content)

  if strings.HasPrefix(info.Audio, "/") {
    info.Audio = fmt.Sprintf("https://vd.789b2d7.com%v", info.Audio)
  }

  audios := []string{}
  if strings.HasSuffix(info.Audio, "mp3") {
    audios = append(audios, info.Audio)
  }

  videos := []string{}

  publishedAt, _ := time.Parse("2006-01-02 15:04:05", info.PublishedAt)

  post, err := r.PostsRepository.Get(info.ID)
  if errors.Is(err, gorm.ErrRecordNotFound) {
    r.PostsRepository.Create(
      info.ID,
      info.Author,
      "",
      info.Title,
      info.Content,
      info.Cover,
      photos,
      audios,
      videos,
      tags,
      0,
      info.LikesCount,
      info.CommentsCount,
      info.CollectionsCount,
      publishedAt,
      2,
    )
  } else {
    values := map[string]interface{}{
      "series_id":         info.SeriesId,
      "vol":               info.Vol,
      "title":             info.Title,
      "content":           info.Content,
      "cover":             info.Cover,
      "photos":            datatypes.NewJSONSlice(photos),
      "audios":            datatypes.NewJSONSlice(audios),
      "tags":              datatypes.NewJSONSlice(tags),
      "views_count":       info.ViewsCount,
      "likes_count":       info.LikesCount,
      "collections_count": info.CollectionsCount,
      "comments_count":    info.CommentsCount,
      "replies_count":     info.RepliesCount,
      "published_at":      publishedAt,
    }
    if post.Status == 0 {
      values["status"] = 2
    }
    r.PostsRepository.Updates(post, values)
  }
  log.Println("post", sourceId)

  return
}

func (r *PostsRepository) Vol(sourceId int64) (err error) {
  tr := &http.Transport{
    DisableKeepAlives: true,
    DialContext:       (&net.Dialer{}).DialContext,
  }

  httpClient := &http.Client{
    Transport: tr,
    Timeout:   time.Duration(15) * time.Second,
  }

  timestamp := time.Now().Unix()

  headers := map[string]string{
    "Content-Type":       "application/x-www-form-urlencoded;charset=utf-8",
    "User-Agent":         "Dalvik/2.1.0 (Linux; U; Android 11; RMX3241 Build/RP1A.200720.011)",
    "sec-ch-ua":          "Not_A Brand\";v=\"8\", \"Chromium\";v=\"120\", \"Google Chrome\";v=\"120\"",
    "sec-ch-ua-mobile":   "?0",
    "sec-ch-ua-platform": "Linux",
    "sec-fetch-mode":     "cors",
    "sec-fetch-dest":     "empty",
    "sec-fetch-site":     "cross-site",
    "Ip":                 "0.0.0.0",
    "Token":              common.GetEnvString("J7TU_TOKEN"),
    "Uuid":               common.GetEnvString("J7TU_UUID"),
    "User-Key":           "",
    "Platform":           "3",
    "Sign":               "",
    "App-Version":        common.GetEnvString("J7TU_VERSION"),
    "Timestamp":          fmt.Sprint(timestamp),
  }

  location := fmt.Sprintf("%v/v2.5/article/detail", common.GetEnvString("J7TU_API_URL"))

  payload := fmt.Sprintf("id=%v", sourceId)

  key := common.GetEnvString("J7TU_AES_KEY")
  iv := common.GetEnvString("J7TU_AES_IV")

  cipherText, err := common.EncryptAES128([]byte(payload), []byte(key), []byte(iv))
  cipherBase64 := base64.StdEncoding.EncodeToString(cipherText)

  content := fmt.Sprintf(
    "0.0.0.0.3.%v.%v.%v",
    timestamp,
    "",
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

  if !strings.Contains(string(body), `"Code"`) && !strings.Contains(string(body), `"code"`) {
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

  var detail *PostDetailResponse
  json.Unmarshal(body, &detail)

  if detail.Data == nil {
    post, _ := r.PostsRepository.Get(sourceId)
    if post.SourceId == sourceId {
      r.PostsRepository.Update(post, "status", 4)
    }
    return
  }

  info := detail.Data

  if strings.HasPrefix(info.Cover, "/") {
    info.Cover = fmt.Sprintf("https://jmtp.whtrny.com%v", info.Cover)
  }

  doc, err := goquery.NewDocumentFromReader(strings.NewReader(info.Content))
  if err != nil {
    return
  }

  photos := []string{}
  doc.Find("img").Each(func(i int, s *goquery.Selection) {
    photo, _ := s.Attr("src")
    photo = common.StripQuery(photo)
    photo = strings.ReplaceAll(photo, "////", "//")
    if strings.HasPrefix(photo, "/") {
      photo = fmt.Sprintf("https://jmtp.whtrny.com%v", photo)
    }
    photos = append(photos, strings.TrimSpace(photo))
  })
  info.Content = doc.Text()

  if strings.HasPrefix(info.Audio, "/") {
    info.Audio = fmt.Sprintf("https://vd.789b2d7.com%v", info.Audio)
  }

  audios := []string{}
  if strings.HasSuffix(info.Audio, "mp3") {
    audios = append(audios, info.Audio)
  }

  post, err := r.PostsRepository.Get(info.ID)
  if errors.Is(err, gorm.ErrRecordNotFound) {
  } else {
    r.PostsRepository.Updates(post, map[string]interface{}{
      "uid": info.Vol,
    })
  }
  log.Println("post", sourceId, info.Vol)

  return
}

func (r *PostsRepository) Package(post *models.Post) (err error) {
  packagepath := fmt.Sprintf(
    "%s/j7tu/%v",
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

  cover := ""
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
    cover = fmt.Sprintf("cover.%s", photo.Extension)
  }

  photos := map[string]string{}
  seriesCover := []string{}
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
    seriesCover = append(seriesCover, photos[key])
    post.Content = strings.ReplaceAll(post.Content, fmt.Sprintf("{<%v>}", url), fmt.Sprintf("{<%v>}", photos[key]))
  }

  re := regexp.MustCompile(`\{<http[^<>]+>\}`)
  post.Content = re.ReplaceAllString(post.Content, "")

  audioUrl := ""
  for _, url := range post.Audios {
    hash := sha1.Sum([]byte(url))
    urlSha1 := hex.EncodeToString(hash[:])
    var audio *mediaModels.Audio
    audio, err = r.AudiosRepository.Get(url, urlSha1)
    if err != nil {
      if errors.Is(err, gorm.ErrRecordNotFound) {
        r.PostsRepository.Update(post, "status", 2)
      }
      log.Println("package posts audio error", url)
      return
    }

    if audio.IsSynced != true {
      log.Println("waiting for photo syncing", audio.Url, audio.Node)
      return
    }
    audioUrl = "play.mp3"
  }

  dst, err := os.Create(fmt.Sprintf("%s/detail.json", packagepath))
  if err != nil {
    return
  }
  defer dst.Close()

  detail := map[string]interface{}{
    "serializeId":   post.SeriesId,
    "episodeNumber": 0,
    "author":        post.Author,
    "via":           post.Author,
    "title":         post.Title,
    "content":       post.Content,
    "sourceURL":     "",
    "audioUrl":      audioUrl,
    "cover":         "",
    "verticalCover": "",
    "seriesCover":   seriesCover,
    "tags":          post.Tags,
    "likeCount":     post.LikesCount,
    "collectCount":  post.CollectionsCount,
    "commentCount":  r.PostsRepository.CommentsCount(post.SourceId),
    "createdAt":     post.PublishedAt.Format("2006-01-02 15:04:05"),
  }

  if cover != "" {
    detail["cover"] = cover
  }

  if len(post.Audios) > 0 {
    detail["audioUrl"] = "play.mp3"
  }

  bf := bytes.NewBuffer([]byte{})
  encoder := json.NewEncoder(bf)
  encoder.SetIndent("", " ")
  encoder.SetEscapeHTML(false)
  encoder.Encode(detail)
  _, err = io.WriteString(dst, bf.String())
  if err != nil {
    return
  }
  log.Println("package path", post.SourceId, packagepath)

  if post.Status == 3 {
    r.PostsRepository.Update(post, "status", 5)
  }

  return
}

func (r *PostsRepository) RePackage(post *models.Post) (err error) {
  packagepath := fmt.Sprintf(
    "%s/j7tu/%v",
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

  cover := ""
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
    cover = fmt.Sprintf("cover.%s", photo.Extension)
  }

  photos := map[string]string{}
  seriesCover := []string{}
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
    seriesCover = append(seriesCover, photos[key])
    post.Content = strings.ReplaceAll(post.Content, fmt.Sprintf("{<%v>}", url), fmt.Sprintf("{<%v>}", photos[key]))
  }

  re := regexp.MustCompile(`\{<http[^<>]+>\}`)
  post.Content = re.ReplaceAllString(post.Content, "")

  dst, err := os.Create(fmt.Sprintf("%s/detail.json", packagepath))
  if err != nil {
    return
  }
  defer dst.Close()

  detail := map[string]interface{}{
    "serializeId":   post.SeriesId,
    "episodeNumber": 0,
    "author":        post.Author,
    "via":           post.Author,
    "title":         post.Title,
    "content":       post.Content,
    "sourceURL":     "",
    "audioUrl":      "",
    "cover":         "",
    "verticalCover": "",
    "seriesCover":   seriesCover,
    "tags":          post.Tags,
    "likeCount":     post.LikesCount,
    "collectCount":  post.CollectionsCount,
    "commentCount":  r.PostsRepository.CommentsCount(post.SourceId),
    "createdAt":     post.PublishedAt.Format("2006-01-02 15:04:05"),
  }

  if cover != "" {
    detail["cover"] = cover
  }

  if len(post.Audios) > 0 {
    detail["audioUrl"] = "play.mp3"
  }

  bf := bytes.NewBuffer([]byte{})
  encoder := json.NewEncoder(bf)
  encoder.SetIndent("", " ")
  encoder.SetEscapeHTML(false)
  encoder.Encode(detail)
  _, err = io.WriteString(dst, bf.String())
  if err != nil {
    return
  }
  log.Println("package path", packagepath)

  src := fmt.Sprintf("%v/j7tu/%v", common.GetEnvString("SCRAPER_STORAGE_PATH"), post.SourceId)
  target := fmt.Sprintf("%v/j7tu/%v", common.GetEnvString("S3FS_J7TU_STORAGE_PATH"), post.SourceId)
  if _, err = os.Stat(path.Join(target, "detail.json")); err == nil {
    log.Println("comic detail.json check okay", post.SourceId)
    os.Remove(path.Join(target, "detail.json"))
  }

  err = common.Copy(path.Join(src, "detail.json"), path.Join(target, "detail.json"))
  if err == nil {
    log.Println("file copy finished", src, target)
  }

  return
}

func (r *PostsRepository) Fix(post *models.Post) (err error) {
  packagepath := path.Join(
    common.GetEnvString("S3FS_J7TU_STORAGE_PATH"),
    "data",
    fmt.Sprintf("%v", post.Vol),
  )

  if post.Topic == "图文" {
    packagepath = path.Join(packagepath, "cover")
  } else if post.Topic == "阅读" {
    packagepath = path.Join(packagepath, "fiction")
  } else {
    packagepath = path.Join(packagepath, "audio")
  }

  err = os.MkdirAll(packagepath, os.ModePerm)
  if err != nil {
    if strings.Contains(err.Error(), "not a directory") {
      r.PostsRepository.Update(post, "status", 207)
      os.Remove(packagepath)
    }
    return
  }

  cover := ""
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
    cover = fmt.Sprintf("cover.%s", photo.Extension)
  }

  var photos = map[string]string{}
  seriesCover := []string{}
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
    seriesCover = append(seriesCover, photos[key])
    post.Content = strings.ReplaceAll(post.Content, fmt.Sprintf("{<%v>}", url), fmt.Sprintf("{<%v>}", photos[key]))
  }

  re := regexp.MustCompile(`\{<http[^<>]+>\}`)
  post.Content = re.ReplaceAllString(post.Content, "")

  dst, err := os.Create(fmt.Sprintf("%s/detail.json", packagepath))
  if err != nil {
    return
  }
  defer dst.Close()

  detail := map[string]interface{}{
    "serializeId":   post.SeriesId,
    "episodeNumber": 0,
    "author":        post.Author,
    "via":           post.Author,
    "title":         post.Title,
    "content":       post.Content,
    "sourceURL":     "",
    "audioUrl":      "",
    "cover":         "",
    "verticalCover": "",
    "seriesCover":   seriesCover,
    "tags":          post.Tags,
    "likeCount":     post.LikesCount,
    "collectCount":  post.CollectionsCount,
    "commentCount":  r.PostsRepository.CommentsCount(post.SourceId),
    "createdAt":     post.PublishedAt.Format("2006-01-02 15:04:05"),
  }

  if cover != "" {
    detail["cover"] = cover
  }

  if len(post.Audios) > 0 {
    detail["audioUrl"] = "play.mp3"
  }

  bf := bytes.NewBuffer([]byte{})
  encoder := json.NewEncoder(bf)
  encoder.SetIndent("", " ")
  encoder.SetEscapeHTML(false)
  encoder.Encode(detail)
  _, err = io.WriteString(dst, bf.String())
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
  src := fmt.Sprintf("%v/j7tu/%v", common.GetEnvString("SCRAPER_STORAGE_PATH"), post.SourceId)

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
    if info, err = os.Stat(path.Join(dst, "content", fmt.Sprintf("cover.%s", photo.Extension))); err == nil {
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

  for i, url := range post.Photos {
    hash := sha1.Sum([]byte(url))
    urlSha1 := hex.EncodeToString(hash[:])
    var photo *mediaModels.Photo
    photo, err = r.PhotosRepository.Get(url, urlSha1)
    if err != nil {
      if errors.Is(err, gorm.ErrRecordNotFound) {
        r.PostsRepository.Update(post, "status", 22)
      }
      log.Println("post photo not exists", post.SourceId, i)
      return
    }
    var info os.FileInfo
    if info, err = os.Stat(path.Join(dst, "content", fmt.Sprintf("pic_%d.%s", i, photo.Extension))); err == nil {
      if info.Size() != photo.Size {
        err = errors.New(fmt.Sprintf("post[%v] [%v] photo size not match", post.SourceId, i))
        r.PostsRepository.Update(post, "status", 22)
        return
      }
      log.Println("post photo check okay", post.SourceId, i)
    } else if errors.Is(err, os.ErrNotExist) {
      log.Println("post photo not exists", post.SourceId, i)
      r.PostsRepository.Update(post, "status", 22)
      return
    }
  }

  for i, url := range post.Audios {
    hash := sha1.Sum([]byte(url))
    urlSha1 := hex.EncodeToString(hash[:])
    var audio *mediaModels.Audio
    audio, err = r.AudiosRepository.Get(url, urlSha1)
    if err != nil {
      if errors.Is(err, gorm.ErrRecordNotFound) {
        r.PostsRepository.Update(post, "status", 22)
      }
      log.Println("post audio not exists", post.SourceId, i)
      return
    }
    var info os.FileInfo
    if info, err = os.Stat(path.Join(dst, "content", fmt.Sprintf("play.%s", audio.Extension))); err == nil {
      if info.Size() != audio.Size {
        err = errors.New(fmt.Sprintf("post[%v] [%v] audio size not match", post.SourceId, i))
        r.PostsRepository.Update(post, "status", 22)
        return
      }
      log.Println("post audio check okay", post.SourceId, i)
    } else if errors.Is(err, os.ErrNotExist) {
      log.Println("post audio not exists", post.SourceId, i)
      r.PostsRepository.Update(post, "status", 22)
      return
    }
  }

  r.PostsRepository.Update(post, "status", 100+post.Status)

  return
}
