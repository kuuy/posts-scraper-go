package _365cg

import (
  "crypto/sha1"
  "encoding/hex"
  "encoding/json"
  "errors"
  "fmt"
  "github.com/PuerkitoBio/goquery"
  "hash/crc32"
  "io"
  "log"
  "net"
  "net/http"
  "net/url"
  "os"
  "path"
  "regexp"
  "slices"
  "strconv"
  "strings"
  "time"

  "gorm.io/datatypes"
  "gorm.io/gorm"

  "scraper.local/posts/common"
  models "scraper.local/posts/models/365cg"
  mediaModels "scraper.local/posts/models/365cg/media"
  repositories "scraper.local/posts/repositories/365cg"
  mediaRepositories "scraper.local/posts/repositories/365cg/media"
)

type PostsRepository struct {
  Db               *gorm.DB
  PhotosRepository *mediaRepositories.PhotosRepository
  VideosRepository *mediaRepositories.VideosRepository
  PostsRepository  *repositories.PostsRepository
}

func (r *PostsRepository) Listings(keywords string, current int) (err error) {
  tr := &http.Transport{
    DisableKeepAlives: true,
    DialContext:       (&net.Dialer{}).DialContext,
  }

  httpClient := &http.Client{
    Transport: tr,
    Timeout:   time.Duration(15) * time.Second,
  }

  headers := map[string]string{
    "User-Agent": "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
  }

  location := fmt.Sprintf("https://365cg.cn/page/%v", current)
  if keywords == "吃瓜爆料" {
    location = fmt.Sprintf("https://365cg.cn/category/%v/page/%v", url.QueryEscape("吃瓜群"), current)
  } else if keywords == "黑料爆料" {
    location = fmt.Sprintf("https://365cg.cn/category/%v/page/%v", url.QueryEscape("吃瓜网"), current)
  }

  req, _ := http.NewRequest("GET", location, nil)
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

  doc, err := goquery.NewDocumentFromReader(resp.Body)
  if err != nil {
    return
  }

  re := regexp.MustCompile(`[0-9\.]+`)
  rt := regexp.MustCompile(`\/([0-9]+)\.`)

  var container *goquery.Selection
  var section *goquery.Selection
  var subSection *goquery.Selection
  var lastSection *goquery.Selection
  var matches []string

  container = doc.Find("body div.post-list-page-plane").Eq(0)
  if container.Nodes == nil {
    html, _ := doc.Html()
    log.Println("location", location, html)
    err = errors.New("container not exists")
    return
  }

  container.Find("div.post-item-container").Each(func(i int, s *goquery.Selection) {
    section = s.Find("div.post-item-thumbnail").Eq(0)
    if section.Nodes == nil {
      return
    }

    subSection = section.Find("img").Eq(0)
    if subSection == nil {
      return
    }
    cover, _ := subSection.Attr("src")
    cover = strings.TrimSpace(cover)
    if strings.HasPrefix(cover, "//") {
      cover = fmt.Sprintf("https:%v", cover)
    } else if strings.HasPrefix(cover, "/") {
      cover = fmt.Sprintf("https://365cg.cn%v", cover)
    }
    log.Println("cover", cover)

    section = s.Find("div.post-item-main").Eq(0)
    if section.Nodes == nil {
      return
    }

    subSection = section.Find("h2 > a").Eq(0)
    if subSection.Nodes == nil {
      return
    }
    link, _ := subSection.Attr("href")
    matches = rt.FindStringSubmatch(link)
    if len(matches) == 0 {
      return
    }
    sourceId, _ := strconv.ParseInt(matches[1], 10, 64)
    log.Println("source_id", sourceId)

    title := strings.TrimSpace(subSection.Text())
    log.Println("title", title)

    section = s.Find("div.post-item-info").Eq(0)
    if section.Nodes == nil {
      return
    }

    subSection = section.Find("div.post-item-meta").Eq(0)
    if subSection.Nodes == nil {
      log.Println("footer section not found")
      return
    }

    lastSection = subSection.Find("span.post-item-time").Eq(0)
    if lastSection.Nodes == nil {
      log.Println("time not found")
      return
    }
    addTimeValue := lastSection.Text()
    if addTimeValue == "今天" {
      addTimeValue = time.Now().Format("2006-01-02")
    }
    addTime, _ := time.Parse("2006-01-02", addTimeValue)
    log.Println("add time", addTime, addTimeValue)

    lastSection = subSection.Find("div.item-post-meta-other > span").Eq(0)
    if lastSection.Nodes == nil {
      log.Println("views count not found")
      return
    }
    matches = re.FindStringSubmatch(lastSection.Text())
    if len(matches) == 0 {
      log.Println("views count not match", lastSection.Text())
      return
    }
    viewsValue, _ := strconv.ParseFloat(matches[0], 64)
    if strings.Contains(subSection.Text(), "K") {
      viewsValue = viewsValue * 1000
    }
    if strings.Contains(subSection.Text(), "W") {
      viewsValue = viewsValue * 10000
    }
    viewsCount := int64(viewsValue)
    log.Println("views count", viewsCount)

    lastSection = subSection.Find("div.item-post-meta-other > span").Eq(1)
    if lastSection.Nodes == nil {
      log.Println("views count not found")
      return
    }
    matches = re.FindStringSubmatch(lastSection.Text())
    if len(matches) == 0 {
      log.Println("views count not match", lastSection.Text())
      return
    }
    commentsValue, _ := strconv.ParseFloat(matches[0], 64)
    if strings.Contains(subSection.Text(), "K") {
      viewsValue = viewsValue * 1000
    }
    if strings.Contains(subSection.Text(), "W") {
      viewsValue = viewsValue * 10000
    }
    commentsCount := int64(commentsValue)
    log.Println("comments count", commentsCount)

    tags := []string{}
    photos := []string{}
    videos := []string{}

    post, err := r.PostsRepository.Get(sourceId)
    if errors.Is(err, gorm.ErrRecordNotFound) {
      r.PostsRepository.Create(
        sourceId,
        0,
        "吃瓜网",
        keywords,
        title,
        "",
        cover,
        photos,
        videos,
        tags,
        viewsCount,
        0,
        commentsCount,
        0,
        0,
      )
    } else {
      values := map[string]interface{}{
        "title":          title,
        "cover":          cover,
        "photos":         datatypes.NewJSONSlice(photos),
        "tags":           datatypes.NewJSONSlice(tags),
        "views_count":    viewsCount,
        "comments_count": commentsCount,
      }
      if post.Topic == "" {
        values["topic"] = keywords
      }
      r.PostsRepository.Updates(post, values)
    }
    log.Println("post", post)
  })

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
    "User-Agent": "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
  }

  location := fmt.Sprintf("https://365cg.cn/%v.html", sourceId)
  log.Println("location", location)

  req, _ := http.NewRequest("GET", location, nil)
  for key, val := range headers {
    req.Header.Set(key, val)
  }
  resp, err := httpClient.Get(location)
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

  doc, err := goquery.NewDocumentFromReader(resp.Body)
  if err != nil {
    return
  }

  var container *goquery.Selection
  var section *goquery.Selection
  var subSection *goquery.Selection

  container = doc.Find("body div.post-content-body").Eq(0)
  if container.Nodes == nil {
    err = errors.New("container not exists")
    return
  }

  section = container.Find("div.post-content").Eq(0)
  if section.Nodes == nil {
    log.Println("header section not exists")
    return
  }

  subSection = section.Find("h1.post-title").Eq(0)
  if section.Nodes == nil {
    log.Println("title not exists")
    return
  }
  title := strings.TrimSpace(subSection.Text())
  log.Println("title", title)

  section = container.Find("div.post-info").Eq(0)
  if section.Nodes == nil {
    log.Println("info section not exists")
    return
  }

  tags := []string{}
  section.Find("div.post-info-left > a").Each(func(i int, s *goquery.Selection) {
    tag := strings.TrimSpace(s.Text())
    if !slices.Contains(tags, tag) {
      tags = append(tags, strings.TrimSpace(s.Text()))
    }
  })
  log.Println("tags", tags)

  topic := ""
  if len(tags) > 0 {
    if slices.Contains(tags, "吃瓜爆料") {
      topic = "吃瓜爆料"
    } else {
      topic = "黑料爆料"
    }
  }

  section = container.Find("div.post-content-post").Eq(0)
  if section.Nodes == nil {
    log.Println("content section not exists")
    return
  }

  subSection = section.Find("div.post-content-content").Eq(0)
  if subSection.Nodes == nil {
    log.Println("content section not exists")
    return
  }
  subSection.Find("a").Each(func(i int, s *goquery.Selection) {
    s.Remove()
  })

  var photos []string
  subSection.Find("img").Each(func(i int, s *goquery.Selection) {
    photo, _ := s.Attr("src")
    photo = common.StripQuery(photo)
    photo = strings.ReplaceAll(photo, "////", "//")
    if strings.HasPrefix(photo, "//") {
      photo = fmt.Sprintf("https:%v", photo)
    } else if strings.HasPrefix(photo, "/") {
      photo = fmt.Sprintf("https://365cg.cn%v", photo)
    }
    photos = append(photos, strings.TrimSpace(photo))
    s.ReplaceWithHtml(fmt.Sprintf(`<img src="%v" />`, photo))
  })
  log.Println("photos", photos)

  content, _ := subSection.Html()
  log.Println("content", content)

  videos := []string{}

  post, err := r.PostsRepository.Get(sourceId)
  if errors.Is(err, gorm.ErrRecordNotFound) {
    r.PostsRepository.Create(
      sourceId,
      0,
      "吃瓜网",
      topic,
      title,
      content,
      "",
      photos,
      videos,
      tags,
      0,
      0,
      0,
      0,
      2,
    )
  } else {
    values := map[string]interface{}{
      "title":   title,
      "content": content,
      "photos":  datatypes.NewJSONSlice(photos),
      "videos":  datatypes.NewJSONSlice(videos),
      "tags":    datatypes.NewJSONSlice(tags),
    }
    if post.Topic == "" {
      post.Topic = topic
    }
    if post.Status == 0 {
      values["status"] = 2
    }
    r.PostsRepository.Updates(post, values)
  }
  log.Println("post", post)

  return
}

func (r *PostsRepository) Package(post *models.Post) (err error) {
  packagepath := fmt.Sprintf(
    "%s/365cg/%v",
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

    post.Content = strings.ReplaceAll(post.Content, url, fmt.Sprintf("pic_%d.%s", i, photo.Extension))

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

  doc, _ := goquery.NewDocumentFromReader(strings.NewReader(post.Content))
  post.Content = doc.Text()

  detail := map[string]interface{}{
    "id":             post.SourceId,
    "author":         post.Author,
    "topic":          post.Topic,
    "title":          post.Title,
    "content":        post.Content,
    "tags":           post.Tags,
    "views_count":    post.ViewsCount,
    "comments_count": post.CommentsCount,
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
    "/data/s3jp/posts/365cg/%v",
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
  src := fmt.Sprintf("%v/365cg/%v", common.GetEnvString("SCRAPER_STORAGE_PATH"), post.SourceId)
  dst := fmt.Sprintf("%v/365cg/%v", common.GetEnvString("S3FS_STORAGE_PATH"), post.SourceId)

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
  dst := fmt.Sprintf("%v/365cg/%v", common.GetEnvString("S3FS_STORAGE_PATH"), post.SourceId)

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

  for i, url := range post.Photos {
    hash := sha1.Sum([]byte(url))
    urlSha1 := hex.EncodeToString(hash[:])
    var photo *mediaModels.Photo
    photo, err = r.PhotosRepository.Get(url, urlSha1)
    if err != nil {
      if errors.Is(err, gorm.ErrRecordNotFound) {
        r.PostsRepository.Update(post, "status", 22)
      }
      return
    }
    var info os.FileInfo
    if info, err = os.Stat(path.Join(dst, fmt.Sprintf("pic_%d.%s", i, photo.Extension))); err == nil {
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

  r.PostsRepository.Update(post, "status", 100+post.Status)

  return
}
