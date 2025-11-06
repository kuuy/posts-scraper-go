package xsijishe

import (
  "context"
  "crypto/sha1"
  "encoding/hex"
  "errors"
  "fmt"
  "log"
  "strconv"
  "strings"
  "time"

  "github.com/go-redis/redis/v8"
  "github.com/nats-io/nats.go"
  "github.com/urfave/cli/v2"
  "gorm.io/datatypes"
  "gorm.io/gorm"

  "scraper.local/posts/common"
  "scraper.local/posts/config"
  scrapersRepositories "scraper.local/posts/repositories/scrapers/xsijishe"
  mediaScrapersRepositories "scraper.local/posts/repositories/scrapers/xsijishe/media"
  postsRepositories "scraper.local/posts/repositories/xsijishe"
  mediaRepositories "scraper.local/posts/repositories/xsijishe/media"
)

type PostsHandler struct {
  Db                      *gorm.DB
  Rdb                     *redis.Client
  Ctx                     context.Context
  Nats                    *nats.Conn
  PostsRepository         *postsRepositories.PostsRepository
  PhotosRepository        *mediaRepositories.PhotosRepository
  ScraperRepository       *scrapersRepositories.PostsRepository
  PhotosScraperRepository *mediaScrapersRepositories.PhotosRepository
}

func NewPostsCommand() *cli.Command {
  var h PostsHandler
  return &cli.Command{
    Name:  "posts",
    Usage: "",
    Before: func(c *cli.Context) error {
      h = PostsHandler{
        Db:   common.NewDB(),
        Rdb:  common.NewRedis(),
        Ctx:  context.Background(),
        Nats: common.NewNats(),
      }
      h.PostsRepository = &postsRepositories.PostsRepository{
        Db:   h.Db,
        Nats: h.Nats,
      }
      h.PhotosRepository = &mediaRepositories.PhotosRepository{
        Db: h.Db,
      }
      h.ScraperRepository = &scrapersRepositories.PostsRepository{
        Db: h.Db,
      }
      h.ScraperRepository.PostsRepository = h.PostsRepository
      h.ScraperRepository.PhotosRepository = h.PhotosRepository
      h.PhotosScraperRepository = &mediaScrapersRepositories.PhotosRepository{
        Db: h.Db,
      }
      return nil
    },
    Subcommands: []*cli.Command{
      {
        Name:  "listings",
        Usage: "",
        Action: func(c *cli.Context) (err error) {
          current := 1
          last := 130
          if c.Args().Get(0) != "" {
            current, _ = strconv.Atoi(c.Args().Get(0))
          }
          if c.Args().Get(1) != "" {
            last, _ = strconv.Atoi(c.Args().Get(1))
          }
          if current < 1 {
            log.Fatal("current is less than 1")
            return nil
          }
          if current > last {
            log.Fatal("current is big than last")
            return nil
          }
          topic := c.Args().Get(2)
          section := c.Args().Get(3)
          if err := h.Listings(topic, section, current, last); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "detail",
        Usage: "",
        Action: func(c *cli.Context) error {
          if c.Args().Get(0) == "" {
            log.Fatal("source id is empty")
            return nil
          }
          sourceID, err := strconv.ParseInt(c.Args().Get(0), 10, 64)
          if err != nil {
            cli.Exit(err.Error(), 1)
          }
          if err = h.Detail(sourceID); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "not-found",
        Usage: "",
        Action: func(c *cli.Context) error {
          if c.Args().Get(0) == "" {
            log.Fatal("source id is empty")
            return nil
          }
          sourceID, err := strconv.ParseInt(c.Args().Get(0), 10, 64)
          if err != nil {
            cli.Exit(err.Error(), 1)
          }
          if err = h.NotFound(sourceID); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "download",
        Usage: "",
        Action: func(c *cli.Context) error {
          if c.Args().Get(0) == "" {
            log.Fatal("source id is empty")
            return nil
          }
          sourceID, err := strconv.ParseInt(c.Args().Get(0), 10, 64)
          if err != nil {
            cli.Exit(err.Error(), 1)
          }
          if err = h.Download(sourceID); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "package",
        Usage: "",
        Action: func(c *cli.Context) error {
          if c.Args().Get(0) == "" {
            log.Fatal("source id is empty")
            return nil
          }
          sourceID, err := strconv.ParseInt(c.Args().Get(0), 10, 64)
          if err != nil {
            cli.Exit(err.Error(), 1)
          }
          if err = h.Package(sourceID); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "clean",
        Usage: "",
        Action: func(c *cli.Context) error {
          if c.Args().Get(0) == "" {
            log.Fatal("source id is empty")
            return nil
          }
          sourceID, err := strconv.ParseInt(c.Args().Get(0), 10, 64)
          if err != nil {
            cli.Exit(err.Error(), 1)
          }
          if err = h.Clean(sourceID); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "sync",
        Usage: "",
        Action: func(c *cli.Context) error {
          if c.Args().Get(0) == "" {
            log.Fatal("source id is empty")
            return nil
          }
          sourceID, err := strconv.ParseInt(c.Args().Get(0), 10, 64)
          if err != nil {
            cli.Exit(err.Error(), 1)
          }
          if err = h.Sync(sourceID); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
    },
  }
}

func (h *PostsHandler) Listings(topic string, section string, current int, last int) (err error) {
  log.Println(fmt.Sprintf("posts listings [%d] [%d] scrapping...", current, last))

  topics := []map[string]interface{}{
    {
      "forum": "综合板块",
      "id":    36,
      "title": "飙车场",
      "sections": []map[string]interface{}{
        {
          "id":    34,
          "title": "合集资源",
        },
        {
          "id":    40,
          "title": "软件工具",
        },
        {
          "id":    37,
          "title": "其他资源",
        },
        {
          "id":    38,
          "title": "失效资源",
        },
      },
    },
    {
      "forum": "综合板块",
      "id":    40,
      "title": "求出处",
      "sections": []map[string]interface{}{
        {
          "id":    26,
          "title": "未上车",
        },
        {
          "id":    27,
          "title": "已上车",
        },
        {
          "id":    31,
          "title": "上车中",
        },
      },
    },
    {
      "forum": "综合板块",
      "id":    67,
      "title": "资源悬赏区",
      "sections": []map[string]interface{}{
        {
          "id":    33,
          "title": "未解决",
        },
        {
          "id":    32,
          "title": "已解决",
        },
        {
          "id":    87,
          "title": "其他",
        },
        {
          "id":    110,
          "title": "AI合成&换脸",
        },
        {
          "id":    182,
          "title": "高价贴(高于5w车票)",
        },
      },
    },
    {
      "forum":    "综合板块",
      "id":       72,
      "title":    "ASMR",
      "sections": []map[string]interface{}{},
    },
    {
      "forum": "综合板块",
      "id":    69,
      "title": "色情文学",
      "sections": []map[string]interface{}{
        {
          "id":    129,
          "title": "都市言情",
        },
        {
          "id":    130,
          "title": "武侠仙侠",
        },
        {
          "id":    131,
          "title": "玄幻奇幻",
        },
        {
          "id":    132,
          "title": "游戏竞技",
        },
        {
          "id":    133,
          "title": "科幻灵异",
        },
        {
          "id":    134,
          "title": "军事历史",
        },
        {
          "id":    135,
          "title": "穿越时空",
        },
        {
          "id":    136,
          "title": "同人系列",
        },
        {
          "id":    168,
          "title": "绿帽NTR",
        },
        {
          "id":    137,
          "title": "常规无黄",
        },
        {
          "id":    138,
          "title": "其他内容",
        },
      },
    },
    {
      "forum": "综合板块",
      "id":    68,
      "title": "闲聊-茶馆",
      "sections": []map[string]interface{}{
        {
          "id":    122,
          "title": "水贴",
        },
        {
          "id":    123,
          "title": "茶馆",
        },
        {
          "id":    124,
          "title": "吃瓜",
        },
      },
    },
    {
      "forum": "图片板块",
      "id":    2,
      "title": "视图写真",
      "sections": []map[string]interface{}{
        {
          "id":    176,
          "title": "各种套图（不漏点）",
        },
        {
          "id":    175,
          "title": "福利姬&网红套图（漏点）",
        },
        {
          "id":    162,
          "title": "明星生图（不漏点）",
        },
      },
    },
    {
      "forum":    "图片板块",
      "id":       39,
      "title":    "GIF出处",
      "sections": []map[string]interface{}{},
    },
    {
      "forum": "图片板块",
      "id":    81,
      "title": "AI/PS合成",
      "sections": []map[string]interface{}{
        {
          "id":    105,
          "title": "大陆名人",
        },
        {
          "id":    106,
          "title": "港澳台名人",
        },
        {
          "id":    107,
          "title": "欧美名人",
        },
        {
          "id":    108,
          "title": "日韩名人",
        },
        {
          "id":    104,
          "title": "其他/合集",
        },
      },
    },
    {
      "forum": "图片板块",
      "id":    82,
      "title": "AI/PS原创合成",
      "sections": []map[string]interface{}{
        {
          "id":    113,
          "title": "大陆名人",
        },
        {
          "id":    114,
          "title": "港澳台名人",
        },
        {
          "id":    115,
          "title": "欧美名人",
        },
        {
          "id":    116,
          "title": "日韩名人",
        },
        {
          "id":    117,
          "title": "其他/合集",
        },
      },
    },
    {
      "forum": "图片板块",
      "id":    84,
      "title": "AI绘画",
      "sections": []map[string]interface{}{
        {
          "id":    146,
          "title": "大陆名人",
        },
        {
          "id":    147,
          "title": "港澳台名人",
        },
        {
          "id":    148,
          "title": "欧美名人",
        },
        {
          "id":    149,
          "title": "日韩名人",
        },
        {
          "id":    165,
          "title": "拟真写实",
        },
        {
          "id":    150,
          "title": "2D",
        },
        {
          "id":    164,
          "title": "2.5D",
        },
        {
          "id":    151,
          "title": "3D",
        },
        {
          "id":    156,
          "title": "cosplay",
        },
        {
          "id":    157,
          "title": "壁纸",
        },
        {
          "id":    170,
          "title": "脱衣",
        },
        {
          "id":    152,
          "title": "绘画教程",
        },
        {
          "id":    153,
          "title": "其他",
        },
      },
    },
    {
      "forum": "图片板块",
      "id":    83,
      "title": "AI绘画原创",
      "sections": []map[string]interface{}{
        {
          "id":    139,
          "title": "大陆名人",
        },
        {
          "id":    140,
          "title": "港澳台名人",
        },
        {
          "id":    141,
          "title": "欧美名人",
        },
        {
          "id":    142,
          "title": "日韩名人",
        },
        {
          "id":    174,
          "title": "网红区",
        },
        {
          "id":    167,
          "title": "拟真写实",
        },
        {
          "id":    143,
          "title": "2D",
        },
        {
          "id":    166,
          "title": "2.5D",
        },
        {
          "id":    144,
          "title": "3D",
        },
        {
          "id":    159,
          "title": "cosplay",
        },
        {
          "id":    158,
          "title": "壁纸",
        },
        {
          "id":    171,
          "title": "脱衣",
        },
        {
          "id":    145,
          "title": "绘画教程",
        },
        {
          "id":    154,
          "title": "其他",
        },
      },
    },
    {
      "forum":    "视频板块",
      "id":       48,
      "title":    "国产视频",
      "sections": []map[string]interface{}{},
    },
    {
      "forum":    "视频板块",
      "id":       49,
      "title":    "欧美视频",
      "sections": []map[string]interface{}{},
    },
    {
      "forum":    "视频板块",
      "id":       51,
      "title":    "日本AV",
      "sections": []map[string]interface{}{},
    },
    {
      "forum":    "视频板块",
      "id":       50,
      "title":    "VR视频",
      "sections": []map[string]interface{}{},
    },
    {
      "forum":    "视频板块",
      "id":       73,
      "title":    "OF资源",
      "sections": []map[string]interface{}{},
    },
    {
      "forum":    "视频板块",
      "id":       37,
      "title":    "AI合成视频",
      "sections": []map[string]interface{}{},
    },
    {
      "forum":    "动漫板块",
      "id":       45,
      "title":    "2D动漫",
      "sections": []map[string]interface{}{},
    },
    {
      "forum":    "动漫板块",
      "id":       44,
      "title":    "3D动漫",
      "sections": []map[string]interface{}{},
    },
    {
      "forum":    "动漫板块",
      "id":       43,
      "title":    "本子漫画",
      "sections": []map[string]interface{}{},
    },
    {
      "forum": "游戏板块",
      "id":    57,
      "title": "PC游戏",
      "sections": []map[string]interface{}{
        {
          "id":    10,
          "title": "3D游戏",
        },
        {
          "id":    11,
          "title": "ACT游戏",
        },
        {
          "id":    81,
          "title": "AVG游戏",
        },
        {
          "id":    82,
          "title": "ADV游戏",
        },
        {
          "id":    80,
          "title": "GLA游戏",
        },
        {
          "id":    9,
          "title": "RPG游戏",
        },
        {
          "id":    8,
          "title": "SLG游戏",
        },
        {
          "id":    83,
          "title": "其他类型",
        },
      },
    },
    {
      "forum":    "游戏板块",
      "id":       58,
      "title":    "手机游戏",
      "sections": []map[string]interface{}{},
    },
    {
      "forum":    "社区站务",
      "id":       60,
      "title":    "通知公告",
      "sections": []map[string]interface{}{},
    },
    {
      "forum":    "社区站务",
      "id":       74,
      "title":    "建议&反馈",
      "sections": []map[string]interface{}{},
    },
    {
      "forum":    "社区站务",
      "id":       70,
      "title":    "失效贴反馈",
      "sections": []map[string]interface{}{},
    },
  }

  for _, row := range topics {
    if topic != "" && topic != row["title"].(string) {
      continue
    }
    forum := row["forum"].(string)
    topicId := row["id"].(int)
    topicTitle := row["title"].(string)

    sections := row["sections"].([]map[string]interface{})
    if len(sections) == 0 {
      for i := current; i <= last; i++ {
        err = h.ScraperRepository.Listings(
          forum,
          topicId,
          topicTitle,
          0,
          "",
          i,
        )
        if err != nil {
          return
        }
        log.Println("posts listings scraper", i)
      }
      continue
    }
    for _, item := range sections {
      sectionId := item["id"].(int)
      sectionTitle := item["title"].(string)

      if section != "" && section != sectionTitle {
        continue
      }

      for i := current; i <= last; i++ {
        err = h.ScraperRepository.Listings(
          forum,
          topicId,
          topicTitle,
          sectionId,
          sectionTitle,
          i,
        )
        if err != nil {
          return
        }
        log.Println("posts listings scraper", i)
      }
    }
  }
  return
}

func (h *PostsHandler) Detail(sourceID int64) (err error) {
  log.Println(fmt.Sprintf("posts detail [%v] scrapping...", sourceID))
  err = h.ScraperRepository.Detail(sourceID)
  log.Println("posts detail scraper")
  return
}

func (h *PostsHandler) NotFound(sourceID int64) (err error) {
  log.Println(fmt.Sprintf("posts not found [%v] scrapping...", sourceID))
  err = h.ScraperRepository.NotFound(sourceID)
  log.Println("posts not found scraper")
  return
}

func (h *PostsHandler) Download(sourceID int64) (err error) {
  log.Println(fmt.Sprintf("posts download [%v] scrapping...", sourceID))
  post, err := h.PostsRepository.Get(sourceID)
  if err != nil {
    return
  }
  if post.Status != 2 {
    log.Println("post can not download now", post.SourceId, post.Status)
    return
  }

  mutex := common.NewMutex(
    h.Rdb,
    h.Ctx,
    fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_TIKTOK3_MEDIA_PHOTOS_PROCESS, post.ID),
  )
  if !mutex.Lock(3 * time.Hour) {
    err = errors.New(fmt.Sprintf("posts download [%v] has been locked...", sourceID))
    return
  }
  defer mutex.Unlock()

  isNotFound := false
  isScrapped := true

  hash := sha1.Sum([]byte(post.Cover))
  urlSha1 := hex.EncodeToString(hash[:])
  if !h.PhotosRepository.IsExists(post.Cover, urlSha1) {
    err = h.PhotosScraperRepository.Download(post.Cover, urlSha1)
    if err != nil {
      log.Println("err", err)
      isScrapped = false
    }
  }

  var photos []string
  for _, url := range post.Photos {
    hash = sha1.Sum([]byte(url))
    urlSha1 = hex.EncodeToString(hash[:])
    if !h.PhotosRepository.IsExists(url, urlSha1) {
      err = h.PhotosScraperRepository.Download(url, urlSha1)
      if err != nil {
        if strings.HasSuffix(err.Error(), "status[404 Not Found] code[404]") {
          isNotFound = true
        } else if strings.HasSuffix(err.Error(), "code = Code(500) desc = decrypt failure") {
          isNotFound = true
        } else {
          log.Println("photo download err", url, err)
          isScrapped = false
        }
      } else {
        photos = append(photos, url)
      }
    } else {
      photos = append(photos, url)
    }
    log.Println("task", post.SourceId, url)
  }

  if isNotFound {
    h.PostsRepository.Updates(post, map[string]interface{}{
      "photos": datatypes.NewJSONSlice(photos),
    })
  }

  if isScrapped {
    h.PostsRepository.Updates(post, map[string]interface{}{
      "status": 3,
    })
  }

  log.Println("posts download finished", post.SourceId, isScrapped, isNotFound)
  return
}

func (h *PostsHandler) Package(sourceID int64) (err error) {
  log.Println(fmt.Sprintf("posts package [%v] scrapping...", sourceID))

  post, err := h.PostsRepository.Get(sourceID)
  if err != nil {
    return
  }
  if post.Status == 5 {
    log.Println("post has been packaged", post.SourceId, post.Status)
    return
  }
  if post.Status != 3 {
    log.Println("post can not package now", post.SourceId, post.Status)
    return
  }

  mutex := common.NewMutex(
    h.Rdb,
    h.Ctx,
    fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_TIKTOK3_POSTS_PACKAGE, post.ID),
  )
  if !mutex.Lock(15 * time.Minute) {
    err = errors.New(fmt.Sprintf("posts download [%v] has been locked...", sourceID))
    return
  }
  defer mutex.Unlock()

  err = h.ScraperRepository.Package(post)

  log.Println("posts package finished", post.SourceId)
  return
}

func (h *PostsHandler) Clean(sourceID int64) (err error) {
  log.Println(fmt.Sprintf("posts package [%v] scrapping...", sourceID))

  post, err := h.PostsRepository.Get(sourceID)
  if err != nil {
    return
  }

  mutex := common.NewMutex(
    h.Rdb,
    h.Ctx,
    fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_TIKTOK3_POSTS_CLEAN, post.ID),
  )
  if !mutex.Lock(15 * time.Minute) {
    err = errors.New(fmt.Sprintf("posts clean [%v] has been locked...", sourceID))
    return
  }
  defer mutex.Unlock()

  err = h.ScraperRepository.Clean(post)

  log.Println("posts clean finished", post.SourceId)
  return
}

func (h *PostsHandler) Sync(sourceID int64) (err error) {
  log.Println(fmt.Sprintf("posts sync [%v] scrapping...", sourceID))

  post, err := h.PostsRepository.Get(sourceID)
  if err != nil {
    return
  }
  if post.Status == 6 {
    log.Println("post has been synced", post.SourceId, post.Status)
    return
  }
  if post.Status != 5 {
    log.Println("post can not sync now", post.SourceId, post.Status)
    return
  }

  mutex := common.NewMutex(
    h.Rdb,
    h.Ctx,
    fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_TIKTOK3_POSTS_SYNC, post.ID),
  )
  if !mutex.Lock(15 * time.Minute) {
    err = errors.New(fmt.Sprintf("posts clean [%v] has been locked...", sourceID))
    return
  }
  defer mutex.Unlock()

  err = h.ScraperRepository.Sync(post)
  if err == nil {
    err = h.ScraperRepository.Clean(post)
    if err == nil {
      h.PostsRepository.Updates(post, map[string]interface{}{
        "status": 6,
      })
    }
  }

  log.Println("posts sync finished", post.SourceId)
  return
}
