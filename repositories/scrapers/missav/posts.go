package missav

import (
  "bytes"
  "crypto/sha1"
  "encoding/hex"
  "encoding/json"
  "errors"
  "fmt"
  "hash/crc32"
  "io"
  "log"
  "net"
  "net/http"
  "net/url"
  "os"
  "path"
  "regexp"
  "strings"
  "time"

  "github.com/PuerkitoBio/goquery"
  "golang.org/x/net/html"
  "gorm.io/datatypes"
  "gorm.io/gorm"

  "scraper.local/posts/common"
  models "scraper.local/posts/models/missav"
  mediaModels "scraper.local/posts/models/missav/media"
  repositories "scraper.local/posts/repositories/missav"
  mediaRepositories "scraper.local/posts/repositories/missav/media"
)

type PostsRepository struct {
  Db               *gorm.DB
  PhotosRepository *mediaRepositories.PhotosRepository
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
    "User-Agent": "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
  }

  src := fmt.Sprintf("https://missav.ai/articles?page=%v", current)

  location := common.GetEnvString("CF_BYPASS_URL")
  params := url.Values{}
  params.Add("url", src)
  params.Add("keyword", "MissAV")

  req, _ := http.NewRequest("GET", location, nil)
  for key, val := range headers {
    req.Header.Set(key, val)
  }
  req.URL.RawQuery = params.Encode()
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

  re := regexp.MustCompile(`/([a-z-0-9]+)$`)

  doc, err := goquery.NewDocumentFromReader(resp.Body)
  if err != nil {
    return
  }

  var container *goquery.Selection
  var section *goquery.Selection
  var subSection *goquery.Selection
  var matches []string

  container = doc.Find("body").Eq(0)
  if container.Nodes == nil {
    err = errors.New("container not exists")
    return
  }

  container.Find("div > div.flex").Each(func(i int, s *goquery.Selection) {
    section = s.Find("div.flex-1 > a").Eq(0)
    if section.Nodes == nil {
      return
    }
    link, _ := section.Attr("href")
    matches = re.FindStringSubmatch(link)
    if len(matches) == 0 {
      return
    }
    slug := matches[1]
    log.Println("slug", slug, link)

    subSection = section.Find("p").Eq(0)
    if subSection.Nodes == nil {
      return
    }
    title := strings.TrimSpace(subSection.Text())
    log.Println("title", title)

    subSection = section.Find("p").Eq(1)
    if subSection.Nodes == nil {
      return
    }
    intro := strings.TrimSpace(subSection.Text())
    log.Println("intro", intro)

    section = s.Find("div.mt-6").Eq(0)
    if section.Nodes == nil {
      return
    }
    subSection = section.Find("div.ml-3 > p").Eq(0)
    if subSection.Nodes == nil {
      return
    }
    author := strings.TrimSpace(subSection.Text())
    log.Println("author", author)

    section = s.Find("div.flex-shrink-0").Eq(0)
    if section.Nodes == nil {
      return
    }
    subSection = section.Find("a > img").Eq(0)
    if subSection.Nodes == nil {
      return
    }
    cover, _ := subSection.Attr("data-src")
    log.Println("cover", cover)

    var tags []string
    section = s.Find("div.flex-1 > p").Eq(0)
    if section.Nodes == nil {
      return
    }
    section.Find("a").Each(func(i int, s *goquery.Selection) {
      tags = append(tags, strings.TrimLeft(strings.TrimSpace(s.Text()), "#"))
      return
    })
    log.Println("tags", tags)

    post, err := r.PostsRepository.Get(slug)
    if errors.Is(err, gorm.ErrRecordNotFound) {
      r.PostsRepository.Create(
        slug,
        0,
        author,
        title,
        intro,
        "",
        cover,
        []string{},
        tags,
        0,
        0,
        0,
        0,
        0,
      )
    } else {
      r.PostsRepository.Updates(post, map[string]interface{}{
        "author": author,
        "title":  title,
        "tags":   datatypes.NewJSONSlice(tags),
      })
    }

    return
  })

  return
}

func (r *PostsRepository) Detail(sourceSlug string) (err error) {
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

  src := fmt.Sprintf("https://missav.ai/articles/%v", sourceSlug)

  location := common.GetEnvString("CF_BYPASS_URL")
  params := url.Values{}
  params.Add("url", src)
  params.Add("keyword", "MissAV")

  req, _ := http.NewRequest("GET", location, nil)
  for key, val := range headers {
    req.Header.Set(key, val)
  }
  req.URL.RawQuery = params.Encode()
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

  var container *goquery.Selection
  var section *goquery.Selection

  container = doc.Find("body").Eq(0)
  if container.Nodes == nil {
    html, _ := doc.Html()
    log.Println("html", html)
    err = errors.New("container not exists")
    return
  }

  section = doc.Find("div.max-w-prose > h3").Eq(0)
  if section.Nodes == nil {
    err = errors.New("title not exists")
    return
  }
  title := strings.TrimSpace(section.Text())
  if title == "" {
    err = errors.New(fmt.Sprintf("[%v] title is empty", sourceSlug))
    return
  }
  log.Println("title", title)

  section = container.Find("div.my-6 > div.ml-3 > p").Eq(0)
  if section.Nodes == nil {
    return
  }
  author := strings.TrimSpace(section.Text())
  log.Println("author", author)

  tags := []string{}
  container.Find("p.text-base > a").Each(func(i int, s *goquery.Selection) {
    tags = append(tags, strings.TrimLeft(strings.TrimSpace(s.Text()), "#"))
    return
  })
  log.Println("tags", tags)

  section = container.Find("article").Eq(0)
  if section.Nodes == nil {
    return
  }

  photos := []string{}
  section.Find("img").Each(func(i int, s *goquery.Selection) {
    photo, _ := s.Attr("src")
    photo = common.StripQuery(photo)
    photo = strings.ReplaceAll(photo, "////", "//")
    if strings.HasPrefix(photo, "/") {
      photo = fmt.Sprintf("https://fourhoi.com%v", photo)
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
  content := section.Text()
  log.Println("content", content)

  post, err := r.PostsRepository.Get(sourceSlug)
  if errors.Is(err, gorm.ErrRecordNotFound) {
    r.PostsRepository.Create(
      sourceSlug,
      0,
      author,
      "",
      "",
      content,
      "",
      photos,
      tags,
      0,
      0,
      0,
      0,
      1,
    )
  } else {
    values := map[string]interface{}{
      "author":  author,
      "content": content,
      "photos":  datatypes.NewJSONSlice(photos),
      "tags":    datatypes.NewJSONSlice(tags),
    }
    if post.Status == 0 {
      values["status"] = 1
    }
    r.PostsRepository.Updates(post, values)
  }

  return
}

func (r *PostsRepository) Package(post *models.Post) (err error) {
  packagepath := fmt.Sprintf(
    "%s/missav/%v",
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

  photos := map[string]string{}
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
    post.Content = strings.ReplaceAll(post.Content, fmt.Sprintf("{<%v>}", url), fmt.Sprintf("{%v}", photos[key]))
  }

  dst, err := os.Create(fmt.Sprintf("%s/detail.json", packagepath))
  if err != nil {
    return
  }
  defer dst.Close()

  detail := map[string]interface{}{
    "id":              post.SourceId,
    "author":          post.Author,
    "title":           post.Title,
    "intro":           post.Intro,
    "content":         post.Content,
    "tags":            post.Tags,
    "views_count":     post.ViewsCount,
    "likes_count":     post.LikesCount,
    "comments_count":  post.CommentsCount,
    "favorites_count": post.FavoritesCount,
  }

  content, _ := json.MarshalIndent(detail, "", " ")

  bf := bytes.NewBuffer([]byte{})
  encoder := json.NewEncoder(bf)
  encoder.SetIndent("", " ")
  encoder.SetEscapeHTML(false)
  encoder.Encode(detail)
  _, err = io.WriteString(dst, string(content))
  if err != nil {
    return
  }
  log.Println("package path", post.SourceId, packagepath)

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
  src := fmt.Sprintf("%v/missav/%v", common.GetEnvString("SCRAPER_STORAGE_PATH"), post.SourceSlug)
  dst := fmt.Sprintf("%v/missav/%v", common.GetEnvString("S3FS_STORAGE_PATH"), post.SourceSlug)

  if _, err = os.Stat(src); err != nil {
    if err != nil {
      if errors.Is(err, os.ErrNotExist) {
        log.Println("post package is empty", post.SourceSlug)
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
  dst := fmt.Sprintf("%v/missav/%v", common.GetEnvString("S3FS_STORAGE_PATH"), post.SourceSlug)

  if _, err = os.Stat(path.Join(dst, "detail.json")); err == nil {
    log.Println("post detail.json check okay", post.SourceSlug)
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
        err = errors.New(fmt.Sprintf("post[%v] cover size not match", post.SourceSlug))
        r.PostsRepository.Update(post, "status", 22)
        return
      }
      log.Println("post cover check okay", post.SourceSlug)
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
      log.Println("post photo not exists", post.SourceSlug, i)
      return
    }
    var info os.FileInfo
    if info, err = os.Stat(path.Join(dst, fmt.Sprintf("pic_%d.%s", i, photo.Extension))); err == nil {
      if info.Size() != photo.Size {
        err = errors.New(fmt.Sprintf("post[%v] [%v] photo size not match", post.SourceSlug, i))
        r.PostsRepository.Update(post, "status", 22)
        return
      }
      log.Println("post photo check okay", post.SourceSlug, i)
    } else if errors.Is(err, os.ErrNotExist) {
      log.Println("post photo not exists", post.SourceSlug, i, path.Join(dst, fmt.Sprintf("pic_%d.%s", i, photo.Extension)))
      r.PostsRepository.Update(post, "status", 22)
      return
    }
  }

  r.PostsRepository.Update(post, "status", 100+post.Status)

  return
}
