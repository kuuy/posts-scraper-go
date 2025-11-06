package modelfun666

import (
  "crypto/sha1"
  "encoding/hex"
  "encoding/json"
  "errors"
  "fmt"
  "hash/crc32"
  "io"
  "log"
  "net/http"
  "net/url"
  "os"
  "regexp"
  "strconv"
  "strings"
  "time"

  "github.com/PuerkitoBio/goquery"
  "golang.org/x/net/http2"
  "gorm.io/datatypes"
  "gorm.io/gorm"

  "scraper.local/posts/common"
  models "scraper.local/posts/models/modelfun666"
  mediaModels "scraper.local/posts/models/modelfun666/media"
  repositories "scraper.local/posts/repositories/modelfun666"
  mediaRepositories "scraper.local/posts/repositories/modelfun666/media"
)

type PostsRepository struct {
  Db               *gorm.DB
  PhotosRepository *mediaRepositories.PhotosRepository
  PostsRepository  *repositories.PostsRepository
}

func (r *PostsRepository) Listings(topic string, current int) (err error) {
  tr := &http2.Transport{
    AllowHTTP: true,
  }

  httpClient := &http.Client{
    Transport: tr,
    Timeout:   time.Duration(15) * time.Second,
  }

  headers := map[string]string{
    "User-Agent": "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
  }

  location := fmt.Sprintf("https://dude.modelfun666.com/%v/", strings.ToLower(url.QueryEscape(topic)))
  if current > 1 {
    location = fmt.Sprintf("%vpage/%v", location, current)
  }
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

  re := regexp.MustCompile(`[0-9\.]+`)
  rt := regexp.MustCompile(`\/([^\/]+)\/$`)

  var container *goquery.Selection
  var section *goquery.Selection
  var subSection *goquery.Selection
  var lastSection *goquery.Selection
  var matches []string

  container = doc.Find("body div.posts-wrapper").Eq(0)
  if container.Nodes == nil {
    err = errors.New("container not exists")
    return
  }

  container.Find("article.post").Each(func(i int, s *goquery.Selection) {
    section = s.Find("div.entry-media").Eq(0)
    if section.Nodes == nil {
      return
    }

    subSection = section.Find("img").Eq(0)
    if subSection == nil {
      return
    }
    cover, _ := subSection.Attr("data-src")
    cover = strings.TrimSpace(cover)
    log.Println("cover", cover)

    section = s.Find("div.entry-wrapper").Eq(0)
    if section.Nodes == nil {
      return
    }

    subSection = section.Find("h2.entry-title > a").Eq(0)
    if subSection.Nodes == nil {
      return
    }
    link, _ := subSection.Attr("href")
    matches = rt.FindStringSubmatch(link)
    if len(matches) == 0 {
      return
    }
    slug := strings.TrimSpace(matches[1])
    log.Println("slug", slug)

    title := strings.TrimSpace(subSection.Text())
    log.Println("title", title)

    subSection = section.Find("div.entry-footer").Eq(0)
    if subSection.Nodes == nil {
      log.Println("footer section not found")
      return
    }

    lastSection = subSection.Find("li.meta-date > time").Eq(0)
    if lastSection.Nodes == nil {
      log.Println("time not found")
      return
    }
    addTimeValue, _ := lastSection.Attr("datetime")
    addTime, _ := time.Parse("2006-01-02T15:04:05-07:00", addTimeValue)
    log.Println("add time", addTime, addTimeValue)

    lastSection = subSection.Find("li.meta-views > span").Eq(0)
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

    tags := []string{}
    if topic == "热门H瓜" {
      tags = append(tags, "黑料吃瓜")
    }
    photos := []string{}

    post, err := r.PostsRepository.Get(slug)
    if errors.Is(err, gorm.ErrRecordNotFound) {
      r.PostsRepository.Create(
        slug,
        topic,
        0,
        "",
        "",
        cover,
        photos,
        tags,
        viewsCount,
        0,
        0,
        0,
        addTime,
        0,
      )
    } else {
      r.PostsRepository.Updates(post, map[string]interface{}{
        "cover":       cover,
        "tags":        datatypes.NewJSONSlice(tags),
        "add_time":    addTime,
        "views_count": viewsCount,
      })
    }
    log.Println("post", post)
  })

  return
}

func (r *PostsRepository) Detail(sourceSlug string) (err error) {
  tr := &http2.Transport{
    AllowHTTP: true,
  }

  httpClient := &http.Client{
    Transport: tr,
    Timeout:   time.Duration(15) * time.Second,
  }

  headers := map[string]string{
    "User-Agent": "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
  }

  location := fmt.Sprintf("https://dude.modelfun666.com/%v/", sourceSlug)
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

  container = doc.Find("body article.article-content").Eq(0)
  if container.Nodes == nil {
    err = errors.New("container not exists")
    return
  }

  section = container.Find("header.entry-header").Eq(0)
  if section.Nodes == nil {
    log.Println("header section not exists")
    return
  }

  subSection = section.Find("h1.entry-title").Eq(0)
  if section.Nodes == nil {
    log.Println("title not exists")
    return
  }
  title := strings.TrimSpace(subSection.Text())
  log.Println("title", title)

  section = container.Find("div.entry-content").Eq(0)
  if section.Nodes == nil {
    log.Println("content section not exists")
    return
  }

  contents := []string{}
  section.Find("p").Each(func(i int, s *goquery.Selection) {
    s.Contents().Each(func(j int, c *goquery.Selection) {
      if goquery.NodeName(c) == "#text" {
        if c.Text() == title {
          return
        }
        contents = append(contents, c.Text())
      }
      if goquery.NodeName(c) == "a" {
        contents[len(contents)-1] = fmt.Sprintf("%v%v", contents[len(contents)-1], c.Text())
      }
    })
  })
  content := strings.Join(contents, `\n`)
  log.Println("content", content)

  subSection = section.Find("p").Eq(1)
  if subSection.Nodes == nil {
    log.Println("photos section not exists")
    return
  }
  var photos []string
  subSection.Find("img").Each(func(i int, s *goquery.Selection) {
    photo, _ := s.Attr("data-srcset")
    photo = common.StripQuery(photo)
    photo = strings.ReplaceAll(photo, "////", "//")
    if strings.HasPrefix(photo, "//") {
      photo = fmt.Sprintf("https:%v", photo)
    }
    photos = append(photos, photo)
  })
  log.Println("photos", photos)

  post, err := r.PostsRepository.Get(sourceSlug)
  if errors.Is(err, gorm.ErrRecordNotFound) {
    r.PostsRepository.Create(
      sourceSlug,
      "",
      0,
      "",
      "",
      "",
      photos,
      []string{},
      0,
      0,
      0,
      0,
      time.Now(),
      0,
    )
  } else {
    values := map[string]interface{}{
      "title":   title,
      "content": content,
      "photos":  datatypes.NewJSONSlice(photos),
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
    "%s/modelfun666/%v",
    common.GetEnvString("SCRAPER_STORAGE_PATH"),
    post.ID,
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

  dst, err := os.Create(fmt.Sprintf("%s/detail.json", packagepath))
  if err != nil {
    return
  }
  defer dst.Close()

  detail := map[string]interface{}{
    "id":          post.SourceId,
    "title":       post.Title,
    "content":     post.Content,
    "tags":        post.Tags,
    "add_time":    post.AddTime.Format("2006-01-02 15:04:05"),
    "views_count": post.ViewsCount,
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
  src := fmt.Sprintf("%v/modelfun666/%v", common.GetEnvString("SCRAPER_STORAGE_PATH"), post.ID)
  dst := fmt.Sprintf("%v/modelfun666/%v", common.GetEnvString("S3FS_STORAGE_PATH"), post.ID)

  if _, err = os.Stat(src); err != nil {
    if err != nil {
      if errors.Is(err, os.ErrNotExist) {
        log.Println("post package is empty", post.ID)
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
