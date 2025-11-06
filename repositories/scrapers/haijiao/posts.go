package haijiao

import (
  "encoding/base64"
  "encoding/json"
  "errors"
  "fmt"
  "io"
  "log"
  "net"
  "net/http"
  "time"

  "gorm.io/gorm"

  repositories "scraper.local/posts/repositories/haijiao"
)

type PostsRepository struct {
  Db              *gorm.DB
  PostsRepository *repositories.PostsRepository
}

func (r *PostsRepository) Listings(channelId int64, current int) (err error) {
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

  location := fmt.Sprintf(
    "https://haijiao.com/api/topic/node/topics?page=%v&nodeId=%v&type=1&limit=%v",
    current,
    channelId,
    100,
  )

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
  if result.Code != 0 && result.Success != true {
    err = errors.New(
      fmt.Sprintf(
        "api error: code[%d] %v",
        result.Code,
        result.Message,
      ),
    )
    return
  }

  var content []byte
  for i := 0; i < 3; i++ {
    content, _ = base64.StdEncoding.DecodeString(result.Data)
    result.Data = string(content)
  }

  var listings *PostListingsResponse
  json.Unmarshal(content, &listings)

  if listings == nil || len(listings.Data) == 0 {
    err = errors.New(
      fmt.Sprintf(
        "empty list: [%v]",
        current,
      ),
    )
    return
  }

  for _, item := range listings.Data {
    if !r.PostsRepository.IsExists(item.ID) {
      r.PostsRepository.Create(
        item.Channel.ID,
        item.ID,
        item.User.ID,
        item.User.Nickname,
        item.Title,
        0,
      )
    }
  }

  //log.Println("page", channelId, current, listings.Page.Total)
  //
  //if listings.Page.Total < current*50 {
  //  err = errors.New(
  //    fmt.Sprintf(
  //      "empty list: [%v]",
  //      current,
  //    ),
  //  )
  //  return
  //}

  log.Println("posts listings finished", channelId, current, listings.Page.Total)

  return
}
