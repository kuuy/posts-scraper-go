package media

import (
  "crypto/sha1"
  "encoding/hex"
  "errors"
  "fmt"
  "hash/crc32"
  "io"
  "math/rand"
  "net"
  "net/http"
  "os"
  "time"

  "github.com/h2non/filetype"
  "github.com/rs/xid"
  "gorm.io/gorm"

  "scraper.local/posts/common"
  models "scraper.local/posts/models/j7tu/media"
)

type AudiosRepository struct {
  Db *gorm.DB
}

func (r *AudiosRepository) Download(url string, urlSha1 string) (err error) {
  tr := &http.Transport{
    DisableKeepAlives: true,
  }
  session := &net.Dialer{}
  tr.DialContext = session.DialContext

  httpClient := &http.Client{
    Transport: tr,
    Timeout:   time.Duration(50) * time.Minute,
  }

  headers := map[string]string{
    "User-Agent": "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
  }

  req, _ := http.NewRequest("GET", url, nil)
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

  tmppath := fmt.Sprintf(
    "%s/.cache/%d/%d",
    common.GetEnvString("SCRAPER_STORAGE_PATH"),
    rand.Intn(50),
    rand.Intn(50),
  )
  err = os.MkdirAll(
    tmppath,
    os.ModePerm,
  )
  if err != nil {
    return
  }

  tmpfile := fmt.Sprintf(
    "%s/%s.download",
    tmppath,
    xid.New().String(),
  )
  dst, err := os.Create(tmpfile)
  if err != nil {
    return
  }
  defer os.Remove(tmpfile)
  defer dst.Close()

  hash := sha1.New()
  t := io.TeeReader(resp.Body, hash)
  _, err = io.Copy(dst, t)
  if err != nil {
    return
  }

  head := make([]byte, 261)
  if _, err = dst.ReadAt(head, 0); err != nil {
    err = errors.New("401 sign invalid")
    return
  }

  kind, _ := filetype.Audio(head)
  if kind == filetype.Unknown {
    kind.MIME.Value = "application/octet-stream"
    kind.Extension = "avi"
  }

  info, err := dst.Stat()
  if err != nil {
    return
  }

  if _, err = dst.Seek(0, 0); err != nil {
    return
  }

  filehash := hex.EncodeToString(hash.Sum(nil))
  crc32q := crc32.MakeTable(0xD5828281)
  i := crc32.Checksum([]byte(filehash), crc32q)
  localpath := fmt.Sprintf(
    "%s/audios/%d/%d",
    common.GetEnvString("SCRAPER_STORAGE_PATH"),
    i/233%50,
    i/89%50,
  )
  err = os.MkdirAll(localpath, os.ModePerm)
  if err != nil {
    return
  }
  localfile := fmt.Sprintf(
    "%s/%s.%s",
    localpath,
    filehash,
    kind.Extension,
  )

  var audio *models.Audio
  if err := r.Db.Where("url_sha1=? AND url=?", urlSha1, url).Take(&audio).Error; errors.Is(err, gorm.ErrRecordNotFound) {
    audio = &models.Audio{
      ID:        xid.New().String(),
      Url:       url,
      UrlSha1:   urlSha1,
      Mime:      kind.MIME.Value,
      Size:      info.Size(),
      Node:      common.GetEnvInt("SCRAPER_STORAGE_NODE"),
      Filehash:  filehash,
      Extension: kind.Extension,
      Timestamp: time.Now().UnixMilli(),
      Status:    1,
    }
    var syncedAudio *models.Audio
    if err := r.Db.Where("filehash=? AND is_synced=?", filehash, true).Take(&syncedAudio).Error; err == nil {
      audio.CloudUrl = syncedAudio.CloudUrl
      audio.IsSynced = true
    }
    r.Db.Create(&audio)
    os.Rename(tmpfile, localfile)
  }

  return
}
