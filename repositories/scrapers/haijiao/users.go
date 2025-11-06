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

type UsersRepository struct {
  Db              *gorm.DB
  UsersRepository *repositories.UsersRepository
}

func (r *UsersRepository) Check(uid int64) (err error) {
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

  location := fmt.Sprintf("https://haijiao.com/api/user/info/%v", uid)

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

  return
}
