package xsijishe

import (
  "crypto/sha1"
  "encoding/hex"
  "encoding/json"
  "errors"
  "fmt"
  "golang.org/x/net/html"
  "gorm.io/datatypes"
  "hash/crc32"
  "io"
  "log"
  "net"
  "net/http"
  "net/url"
  "os"
  "path"
  "regexp"
  "strconv"
  "strings"
  "time"

  "github.com/PuerkitoBio/goquery"
  "gorm.io/gorm"

  "scraper.local/posts/common"
  models "scraper.local/posts/models/xsijishe"
  mediaModels "scraper.local/posts/models/xsijishe/media"
  repositories "scraper.local/posts/repositories/xsijishe"
  mediaRepositories "scraper.local/posts/repositories/xsijishe/media"
)

type PostsRepository struct {
  Db               *gorm.DB
  PhotosRepository *mediaRepositories.PhotosRepository
  PostsRepository  *repositories.PostsRepository
}

func (r *PostsRepository) Listings(
  forum string,
  topicId int,
  topicTitle string,
  sectionId int,
  sectionTitle string,
  current int,
) (err error) {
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
    "Cookie":     common.GetEnvString("SIJISHE_COOKIE"),
  }

  location := fmt.Sprintf(
    "https://xsijishe.net/forum.php?mod=forumdisplay&fid=%v&filter=typeid&typeid=%v&page=%v",
    topicId,
    sectionId,
    current,
  )
  if sectionId == 0 {
    location = fmt.Sprintf(
      "https://xsijishe.net/forum.php?mod=forumdisplay&fid=%v&page=%v",
      topicId,
      current,
    )
  }
  log.Println("location", location)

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

  re := regexp.MustCompile(`thread-([0-9]+)`)

  doc, err := goquery.NewDocumentFromReader(resp.Body)
  if err != nil {
    return
  }

  var container *goquery.Selection
  var section *goquery.Selection
  var subSection *goquery.Selection
  var lastSection *goquery.Selection
  var matches []string

  container = doc.Find("div#threadlist").Eq(0)
  if container.Nodes == nil {
    err = errors.New("container not exists")
    return
  }

  container.Find("div.nex_forum_lists").Each(func(i int, s *goquery.Selection) {
    section = s.Find("div.nex_forum_lists_mids").Eq(0)
    if section.Nodes == nil {
      err = errors.New("forum list not exists")
      return
    }
    subSection = section.Find("div.nex_forumtit_top > a").Eq(0)
    if subSection.Nodes == nil {
      err = errors.New("forum list top not exists")
      return
    }
    link, _ := subSection.Attr("href")
    matches = re.FindStringSubmatch(link)
    if len(matches) == 0 {
      err = errors.New("forum list link not match")
      return
    }
    sourceId, _ := strconv.ParseInt(matches[1], 10, 64)
    log.Println("source_id", sourceId)
    subSection.Find("img").Remove()
    subSection.Find("style").Remove()
    title := strings.TrimSpace(subSection.Text())
    log.Println("title", title)

    subSection = section.Find("div.nex_forumtit_sums").Eq(0)
    if subSection.Nodes == nil {
      err = errors.New("forum list intro not match")
      return
    }
    intro := strings.TrimSpace(subSection.Text())
    log.Println("intro", intro)

    subSection = section.Find("div.nex_foruminfomore").Eq(0)
    if subSection.Nodes == nil {
      err = errors.New("forum list more not match")
      return
    }
    lastSection = subSection.Find("span.nex_view").Eq(0)
    viewsCount, _ := strconv.ParseInt(lastSection.Text(), 10, 64)
    lastSection = subSection.Find("span.nex_reply").Eq(0)
    commentsCount, _ := strconv.ParseInt(lastSection.Text(), 10, 64)
    log.Println("views and comments count", viewsCount, commentsCount)

    section = s.Find("div.nex_forum_lists_tops").Eq(0)
    if section.Nodes == nil {
      err = errors.New("forum list tops not match")
      return
    }
    subSection = section.Find("div.nex_authorinfo > div.nex_threads_author > a").Eq(0)
    if subSection.Nodes == nil {
      err = errors.New("forum list author not match")
      return
    }
    author := strings.TrimSpace(subSection.Text())
    log.Println("author", author)

    subSection = section.Find("span.nex_ftdate").Eq(0)
    if subSection.Nodes == nil {
      err = errors.New("forum list author info not match")
      return
    }
    publishDate, _ := subSection.Attr("title")
    log.Println("publish date", publishDate)
    publishedAt, _ := time.Parse("2006-1-2", publishDate)
    log.Println("publish at", publishedAt)

    post, err := r.PostsRepository.Get(sourceId)
    if errors.Is(err, gorm.ErrRecordNotFound) {
      r.PostsRepository.Create(
        sourceId,
        0,
        author,
        forum,
        topicTitle,
        sectionTitle,
        title,
        "",
        map[string]interface{}{},
        []string{},
        []string{},
        []string{},
        publishedAt,
        viewsCount,
        0,
        commentsCount,
        0,
        1,
      )
    } else {
      r.PostsRepository.Updates(post, map[string]interface{}{
        "author":       author,
        "forum":        forum,
        "topic":        topicTitle,
        "section":      sectionTitle,
        "title":        title,
        "published_at": publishedAt,
      })
    }

    return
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
    "Cookie":     common.GetEnvString("SIJISHE_COOKIE"),
  }

  src := fmt.Sprintf(
    "https://sijishecn.cc/forum.php?mod=viewthread&tid=%v",
    sourceId,
  )

  location := common.GetEnvString("CF_BYPASS_URL")
  params := url.Values{}
  params.Add("url", src)
  params.Add("keyword", "postlist")
  log.Println("location:", location)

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
  var subSection *goquery.Selection

  container = doc.Find("div#postlist").Eq(0)
  if container.Nodes == nil {
    section = doc.Find("div#messagetext").Eq(0)
    if section.Nodes != nil && strings.Contains(section.Text(), "本帖要求阅读权限高于") {
      post, err := r.PostsRepository.Get(sourceId)
      if !errors.Is(err, gorm.ErrRecordNotFound) {
        r.PostsRepository.Update(post, "status", 11)
      }
    }
    err = errors.New("container not exists")
    return
  }

  section = container.Find("div.vwthdtit").Eq(0)
  if section.Nodes == nil {
    return
  }
  subSection = section.Find("h1 > span#thread_subject").Eq(0)
  if subSection.Nodes == nil {
    return
  }
  title := strings.TrimSpace(subSection.Text())
  log.Println("title", title)
  section.Remove()

  content := ""
  photos := []string{}

  section = container.Find("div.t_fsz").Eq(0)
  if section.Nodes == nil {
    section = container.Find("div.pcbs").Eq(0)
    if section.Nodes == nil {
      return
    }
  }

  section.Find("i.pstatus").Each(func(i int, s *goquery.Selection) {
    s.ReplaceWithNodes(&html.Node{
      Type: html.TextNode,
      Data: "",
    })
    return
  })
  section.Find("font").Each(func(i int, s *goquery.Selection) {
    val := ""
    class, _ := s.Attr("class")
    if class == "" {
      val = s.Text()
    }
    s.ReplaceWithNodes(&html.Node{
      Type: html.TextNode,
      Data: val,
    })
    return
  })
  section.Find("span").Each(func(i int, s *goquery.Selection) {
    style, _ := s.Attr("style")
    if strings.Contains(style, "display:none") {
      s.ReplaceWithNodes(&html.Node{
        Type: html.TextNode,
        Data: "",
      })
    }
    return
  })
  section.Find("div.modact").Each(func(i int, s *goquery.Selection) {
    s.ReplaceWithNodes(&html.Node{
      Type: html.TextNode,
      Data: "",
    })
    return
  })
  section.Find("div.tip").Each(func(i int, s *goquery.Selection) {
    style, _ := s.Attr("style")
    if strings.Contains(style, "display: none") {
      s.ReplaceWithNodes(&html.Node{
        Type: html.TextNode,
        Data: "",
      })
    }
    return
  })

  appendContent := ""
  subSection = section.Find("div.pattl").Eq(0)
  if subSection.Nodes != nil {
    subSection.Find("ignore_js_op").Each(func(i int, s *goquery.Selection) {
      s.Find("img").Each(func(i int, s *goquery.Selection) {
        photo, _ := s.Attr("file")
        if photo == "" {
          return
        }
        photo = common.StripQuery(photo)
        photo = strings.ReplaceAll(photo, "////", "//")
        if strings.HasPrefix(photo, "/") {
          photo = fmt.Sprintf("https://sijishecn.cc%v", photo)
        }
        if strings.HasPrefix(photo, "data/") {
          photo = fmt.Sprintf("https://sijishecn.cc/%v", photo)
        }
        appendContent = fmt.Sprintf("%v\n{<%v>}", appendContent, strings.TrimSpace(photo))
      })
      return
    })
  }
  log.Println("appendContent", appendContent)

  section.Find("img").Each(func(i int, s *goquery.Selection) {
    photo, _ := s.Attr("file")
    if photo == "" {
      return
    }
    photo = common.StripQuery(photo)
    photo = strings.ReplaceAll(photo, "////", "//")
    if strings.HasPrefix(photo, "/") {
      photo = fmt.Sprintf("https://sijishecn.cc%v", photo)
    }
    if strings.HasPrefix(photo, "data/") {
      photo = fmt.Sprintf("https://sijishecn.cc/%v", photo)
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

  section.Find("style").Remove()

  pan := []string{}
  section.Find("div.downt > div.button_w > a").Each(func(i int, s *goquery.Selection) {
    panUrl, _ := s.Attr("href")
    pan = append(pan, panUrl)
  })

  subSection.ReplaceWithNodes(&html.Node{
    Type: html.TextNode,
    Data: "",
  })

  content = strings.TrimSpace(section.Text())
  if appendContent != "" {
    content = fmt.Sprintf("%v\n%v", content, appendContent)
  }
  log.Println("content", content)

  summary := map[string]interface{}{}
  section = container.Find("div.typeoption > table").Eq(0)
  if section.Nodes != nil {
    section.Find("tbody > tr").Each(func(i int, s *goquery.Selection) {
      key := strings.TrimRight(strings.TrimSpace(s.Find("th").Eq(0).Text()), ":")
      val := strings.TrimSpace(s.Find("td").Eq(0).Text())
      summary[key] = val
    })
  }
  log.Println("summary", summary)
  log.Println("pan", pan)

  post, err := r.PostsRepository.Get(sourceId)
  if errors.Is(err, gorm.ErrRecordNotFound) {
  } else {
    values := map[string]interface{}{
      "content": content,
      "summary": datatypes.JSONMap(summary),
      "pan":     datatypes.NewJSONSlice(pan),
      "photos":  datatypes.NewJSONSlice(photos),
    }
    if post.Status == 1 {
      values["status"] = 2
    }
    r.PostsRepository.Updates(post, values)
  }

  return
}

func (r *PostsRepository) NotFound(sourceId int64) (err error) {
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
    "Cookie":     common.GetEnvString("SIJISHE_COOKIE"),
  }

  location := fmt.Sprintf(
    "https://sijishecn.cc/forum.php?mod=viewthread&tid=%v",
    sourceId,
  )

  log.Println("location:", location)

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
    if strings.HasSuffix(err.Error(), "status[404 Not Found] code[404]") {
      post, err := r.PostsRepository.Get(sourceId)
      if !errors.Is(err, gorm.ErrRecordNotFound) {
        r.PostsRepository.Update(post, "status", 4)
      }
    }
    return
  }

  return
}

func (r *PostsRepository) Package(post *models.Post) (err error) {
  packagepath := fmt.Sprintf(
    "%s/xsijishe/%v",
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
    "content":         post.Content,
    "summary":         post.Summary,
    "pan":             post.Pan,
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
  src := fmt.Sprintf("%v/xsijishe/%v", common.GetEnvString("SCRAPER_STORAGE_PATH"), post.SourceId)
  dst := fmt.Sprintf("%v/xsijishe/%v", common.GetEnvString("S3FS_STORAGE_PATH"), post.SourceId)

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
  dst := fmt.Sprintf("%v/xsijishe/%v", common.GetEnvString("S3FS_STORAGE_PATH"), post.SourceId)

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
    if info, err = os.Stat(path.Join(dst, fmt.Sprintf("pic_%d.%s", i, photo.Extension))); err == nil {
      if info.Size() != photo.Size {
        err = errors.New(fmt.Sprintf("post[%v] [%v] photo size not match", post.SourceId, i))
        r.PostsRepository.Update(post, "status", 22)
        return
      }
      log.Println("post photo check okay", post.SourceId, i)
    } else if errors.Is(err, os.ErrNotExist) {
      log.Println("post photo not exists", post.SourceId, i, path.Join(dst, fmt.Sprintf("pic_%d.%s", i, photo.Extension)))
      r.PostsRepository.Update(post, "status", 22)
      return
    }
  }

  r.PostsRepository.Update(post, "status", 100+post.Status)

  return
}
