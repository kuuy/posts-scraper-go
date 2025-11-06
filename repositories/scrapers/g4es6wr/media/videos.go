package media

import (
  "bufio"
  "crypto/sha1"
  "encoding/hex"
  "errors"
  "fmt"
  "hash/crc32"
  "io"
  "log"
  "math/rand"
  "net"
  "net/http"
  "os"
  "os/exec"
  "strings"
  "syscall"
  "time"

  "github.com/h2non/filetype"
  "github.com/kuuy/hlsdl"
  "github.com/rs/xid"
  "gorm.io/gorm"

  "scraper.local/posts/common"
  "scraper.local/posts/grpc/services"
  models "scraper.local/posts/models/g4es6wr/media"
)

type VideosRepository struct {
  Service *services.Aes
  Db      *gorm.DB
}

func (r *VideosRepository) Download(src string, srcSha1 string) (err error) {
  tr := &http.Transport{
    DisableKeepAlives: true,
  }
  session := &net.Dialer{}
  tr.DialContext = session.DialContext

  httpClient := &http.Client{
    Transport: tr,
    Timeout:   time.Duration(100) * time.Minute,
  }

  headers := map[string]string{
    "User-Agent": "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
    "Cookie":     common.GetEnvString("85PO_COOKIE"),
  }

  req, _ := http.NewRequest("GET", src, nil)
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

  tmpid := xid.New().String()
  tmpfile := fmt.Sprintf(
    "%s/%s.download",
    tmppath,
    tmpid,
  )

  var t io.Reader
  var file *os.File
  hash := sha1.New()

  if strings.Contains(src, "master.m3u8") {
    body, _ := io.ReadAll(resp.Body)
    data := strings.Split(string(body), "\n")

    hls := ""
    for _, item := range data {
      if strings.HasPrefix(item, "#") || item == "" {
        continue
      }
      if strings.HasPrefix(item, "http") {
        hls = item
      } else {
        hls = strings.ReplaceAll(common.StripQuery(src), "master.m3u8", item)
      }
      if strings.Contains(hls, "1080") {
        break
      }
    }

    if hls == "" {
      err = errors.New("hls url is empty")
      return
    }

    log.Println("hls", hls)

    hlsDL := hlsdl.New(hls, nil, tmppath, fmt.Sprintf("%s.download", tmpid), 64, true)
    _, err = hlsDL.Download()
    if err != nil {
      return
    }

    file, err = os.Open(tmpfile)
    if err != nil {
      return
    }
    defer file.Close()

    t = io.TeeReader(file, hash)
    _, err = io.Copy(io.Discard, t)
    if err != nil {
      return
    }
  } else if strings.Contains(src, ".m3u8") {
    hlsDL := hlsdl.New(src, nil, tmppath, fmt.Sprintf("%s.download", tmpid), 64, true)
    _, err = hlsDL.Download()
    if err != nil {
      return
    }

    file, err = os.Open(tmpfile)
    if err != nil {
      return
    }
    defer file.Close()

    t = io.TeeReader(file, hash)
    _, err = io.Copy(io.Discard, t)
    if err != nil {
      return
    }
  } else {
    file, err = os.Create(tmpfile)
    if err != nil {
      return
    }
    defer os.Remove(tmpfile)
    defer file.Close()

    t = io.TeeReader(resp.Body, hash)
    _, err = io.Copy(file, t)
    if err != nil {
      return
    }
  }

  head := make([]byte, 261)
  if _, err = file.ReadAt(head, 0); err != nil {
    return
  }

  kind, _ := filetype.Video(head)
  if kind == filetype.Unknown {
    kind.MIME.Value = "application/octet-stream"
    kind.Extension = "avi"
  }

  info, err := file.Stat()
  if err != nil {
    return
  }

  filehash := hex.EncodeToString(hash.Sum(nil))
  crc32q := crc32.MakeTable(0xD5828281)
  i := crc32.Checksum([]byte(filehash), crc32q)
  localpath := fmt.Sprintf(
    "%s/videos/%d/%d",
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

  var video *models.Video
  if err := r.Db.Where("url_sha1=? AND url=?", srcSha1, src).Take(&video).Error; errors.Is(err, gorm.ErrRecordNotFound) {
    video = &models.Video{
      ID:        xid.New().String(),
      Url:       src,
      UrlSha1:   srcSha1,
      Mime:      kind.MIME.Value,
      Size:      info.Size(),
      Node:      common.GetEnvInt("SCRAPER_STORAGE_NODE"),
      Filehash:  filehash,
      Extension: kind.Extension,
      Timestamp: time.Now().UnixMilli(),
      Status:    1,
    }
    var syncedVideo *models.Video
    if err := r.Db.Where("filehash=? AND is_synced=?", filehash, true).Take(&syncedVideo).Error; err == nil {
      video.CloudUrl = syncedVideo.CloudUrl
      video.IsSynced = true
    }
    r.Db.Create(&video)
    os.Rename(tmpfile, localfile)
  }

  return
}

func (r *VideosRepository) IsCorrupted(path string) bool {
  var args []string
  args = append(args, "-v")
  args = append(args, "error")
  args = append(args, "-i")
  args = append(args, path)
  cmd := exec.Command("/usr/bin/ffmpeg", args...)
  stdout, err := cmd.StdoutPipe()
  cmd.Stderr = cmd.Stdout
  if err != nil {
    log.Println("error occurred", err.Error())
    return false
  }
  if err = cmd.Start(); err != nil {
    log.Println("error occurred", err.Error())
    return false
  }
  pid := cmd.Process.Pid
  defer func() {
    syscall.Kill(pid, syscall.SIGKILL)
  }()
  scanner := bufio.NewScanner(stdout)
  for scanner.Scan() {
    content := scanner.Text()
    if strings.Contains(content, "Invalid NAL unit size") {
      return true
    }
  }
  return false
}
