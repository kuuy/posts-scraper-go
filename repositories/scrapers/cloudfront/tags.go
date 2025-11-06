package cloudfront

import (
  "encoding/json"
  "errors"
  "fmt"
  "io"
  "log"
  "net"
  "net/http"
  "time"

  "gorm.io/gorm"

  repositories "scraper.local/posts/repositories/cloudfront"
)

type TagsRepository struct {
  Db             *gorm.DB
  TagsRepository *repositories.TagsRepository
}

func (r *TagsRepository) Listings() (err error) {
  tr := &http.Transport{
    DisableKeepAlives: true,
    DialContext:       (&net.Dialer{}).DialContext,
  }

  httpClient := &http.Client{
    Transport: tr,
    Timeout:   time.Duration(15) * time.Second,
  }

  location := "https://d2z1n0zbat0bkf.cloudfront.net/api/setapp.php"

  req, _ := http.NewRequest("GET", location, nil)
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

  log.Println("tags listings", string(body))

  var result *ApiResponse
  json.Unmarshal(body, &result)
  if result.Code != 200 {
    err = errors.New(
      fmt.Sprintf(
        "api error: code[%d]",
        result.Code,
      ),
    )
    return
  }

  var listings *TagsListingsResponse
  json.Unmarshal(body, &listings)

  for _, row := range listings.Data {
    for _, item := range row.List {
      log.Println("item", row.Title, item.Title)
      _, err := r.TagsRepository.Get(item.Title)
      if errors.Is(err, gorm.ErrRecordNotFound) {
        r.TagsRepository.Create(
          row.Title,
          item.Title,
        )
      }
    }
  }

  return
}
