package haijiao

import (
  "encoding/json"
  "errors"
  "fmt"
  "io"
  "net"
  "net/http"
  "time"

  "gorm.io/gorm"

  repositories "scraper.local/posts/repositories/haijiao"
)

type ChannelsRepository struct {
  Db                 *gorm.DB
  ChannelsRepository *repositories.ChannelsRepository
}

func (r *ChannelsRepository) Listings(parentId int64) (err error) {
  tr := &http.Transport{
    DisableKeepAlives: true,
    DialContext:       (&net.Dialer{}).DialContext,
  }

  httpClient := &http.Client{
    Transport: tr,
    Timeout:   time.Duration(15) * time.Second,
  }

  headers := map[string]string{
    "User-Agent": "Dalvik/2.1.0 (Linux; U; Android 11; RMX3241 Build/RP1A.200720.011)",
  }

  location := fmt.Sprintf("https://haijiao.com/api/topic/node?nodeId=%v", parentId)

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

  body, _ := io.ReadAll(resp.Body)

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

  //var listings *ChannelListingsResponse
  //json.Unmarshal(body, &listings)
  //
  //if len(listings.Data) == 0 {
  //  err = errors.New(
  //    fmt.Sprintf(
  //      "empty list: [%v]",
  //      current,
  //    ),
  //  )
  //  return
  //}
  //
  //topic := ""
  //if kind == 1 {
  //  topic = "图文"
  //} else if kind == 2 {
  //  topic = "阅读"
  //} else if kind == 5 {
  //  topic = "电台"
  //}
  //
  //for _, item := range listings.Data {
  //  if strings.HasPrefix(item.Cover, "/") {
  //    item.Cover = fmt.Sprintf("https://jmtp.whtrny.com%v", item.Cover)
  //  }
  //
  //  if strings.HasPrefix(item.Audio, "/") {
  //    item.Audio = fmt.Sprintf("https://vd.789b2d7.com%v", item.Audio)
  //  }
  //
  //  tags := []string{}
  //  photos := []string{}
  //  audios := []string{}
  //  videos := []string{}
  //
  //  if strings.HasSuffix(item.Audio, "mp3") {
  //    audios = append(audios, item.Audio)
  //  }
  //
  //  if len(item.Tags) > 0 {
  //    tags = item.Tags
  //  }
  //
  //  publishedAt := time.Now()
  //
  //  post, err := r.ChannelsRepository.Get(item.ID)
  //  if errors.Is(err, gorm.ErrRecordNotFound) {
  //    r.ChannelsRepository.Create(
  //      item.ID,
  //      item.Author,
  //      topic,
  //      item.Title,
  //      item.Content,
  //      item.Cover,
  //      photos,
  //      audios,
  //      videos,
  //      tags,
  //      0,
  //      item.LikesCount,
  //      item.CommentsCount,
  //      item.CollectionsCount,
  //      publishedAt,
  //      0,
  //    )
  //  } else {
  //    values := map[string]interface{}{
  //      "title":             item.Title,
  //      "cover":             item.Cover,
  //      "tags":              datatypes.NewJSONSlice(tags),
  //      "views_count":       item.ViewsCount,
  //      "likes_count":       item.LikesCount,
  //      "collections_count": item.CollectionsCount,
  //      "comments_count":    item.CommentsCount,
  //      "replies_count":     item.RepliesCount,
  //    }
  //    if post.Topic == "" {
  //      values["topic"] = topic
  //    }
  //    r.ChannelsRepository.Updates(post, values)
  //  }
  //  log.Println("item", item)
  //}

  return
}
