package j7tu

import (
  "errors"
  "fmt"
  "time"

  "github.com/nats-io/nats.go"
  "github.com/rs/xid"
  "gorm.io/datatypes"
  "gorm.io/gorm"

  "scraper.local/posts/models/j7tu"
)

type PostsRepository struct {
  Db   *gorm.DB
  Nats *nats.Conn
}

func (r *PostsRepository) Count(conditions map[string]interface{}) int64 {
  var total int64
  query := r.Db.Model(&j7tu.Post{})
  if _, ok := conditions["status"]; ok {
    query.Where("status", conditions["status"].(int))
  } else {
    query.Where("status IN (1,2,3)")
  }
  query.Count(&total)
  return total
}

func (r *PostsRepository) Listings(conditions map[string]interface{}, current int, pageSize int) []*j7tu.Post {
  var posts []*j7tu.Post
  query := r.Db.Select([]string{
    "id",
    "source_id",
    "title",
    "cover",
    "authors",
    "tags",
    "intro",
    "chapters",
    "add_date",
  })
  if _, ok := conditions["status"]; ok {
    query.Where("status", conditions["status"].(int))
  } else {
    query.Where("status IN (1,2,3)")
  }
  query.Order("timestamp desc")
  query.Offset((current - 1) * pageSize).Limit(pageSize).Find(&posts)
  return posts
}

func (r *PostsRepository) Find(id string) (entity *j7tu.Post, err error) {
  err = r.Db.First(&entity, "id=?", id).Error
  return
}

func (r *PostsRepository) Get(sourceID int64) (entity *j7tu.Post, err error) {
  err = r.Db.Where("source_id", sourceID).Take(&entity).Error
  return
}

func (r *PostsRepository) GetByPhoto(url string) (entity *j7tu.Post, err error) {
  err = r.Db.Where(fmt.Sprintf("status IN (1,2,3) AND (cover='%s' OR photos::jsonb ? '%s')", url, url)).Take(&entity).Error
  return
}

func (r *PostsRepository) GetByAudio(url string) (entity *j7tu.Post, err error) {
  err = r.Db.Where(fmt.Sprintf("status IN (1,2,3) AND audios::jsonb ? '%s'", url)).Take(&entity).Error
  return
}

func (r *PostsRepository) GetByVideo(url string) (entity *j7tu.Post, err error) {
  err = r.Db.Where(fmt.Sprintf("status IN (1,2,3) AND videos::jsonb ? '%s'", url)).Take(&entity).Error
  return
}

func (r *PostsRepository) CommentsCount(sourceId int64) int64 {
  var total int64
  r.Db.Model(&j7tu.Comment{}).Where("source_id=? AND reply_id=0", sourceId).Count(&total)
  return total
}

func (r *PostsRepository) Ranking(
  fields []string,
  conditions map[string]interface{},
  sortField string,
  sortType int,
  limit int,
) []*j7tu.Post {
  var posts []*j7tu.Post
  query := r.Db.Select(fields)
  if _, ok := conditions["status"].(int); ok {
    query.Where("status", conditions["status"].(int))
  } else if _, ok = conditions["status"].([]int); ok {
    query.Where("status", conditions["status"].([]int))
  } else {
    query.Where("status IN (1,2,3)")
  }
  if sortField != "" {
    if sortType == 1 {
      query.Order(fmt.Sprintf("%v ASC", sortField))
    } else if sortType == -1 {
      query.Order(fmt.Sprintf("%v DESC", sortField))
    }
  }
  query.Limit(limit).Find(&posts)
  return posts
}

func (r *PostsRepository) IsExists(sourceID int64) bool {
  var entity *j7tu.Post
  result := r.Db.Where("source_id", sourceID).Take(&entity)
  if errors.Is(result.Error, gorm.ErrRecordNotFound) {
    return false
  }
  return true
}

func (r *PostsRepository) Create(
  sourceId int64,
  author string,
  topic string,
  title string,
  content string,
  cover string,
  photos []string,
  audios []string,
  videos []string,
  tags []string,
  viewsCount int64,
  likesCount int64,
  commentsCount int64,
  favoritesCount int64,
  publishedAt time.Time,
  status int,
) (id string, err error) {
  id = xid.New().String()
  entity := &j7tu.Post{
    ID:               id,
    SourceId:         sourceId,
    Author:           author,
    Topic:            topic,
    Title:            title,
    Content:          content,
    Cover:            cover,
    Photos:           datatypes.NewJSONSlice(photos),
    Audios:           datatypes.NewJSONSlice(audios),
    Videos:           datatypes.NewJSONSlice(videos),
    Tags:             datatypes.NewJSONSlice(tags),
    ViewsCount:       viewsCount,
    LikesCount:       likesCount,
    CommentsCount:    commentsCount,
    CollectionsCount: favoritesCount,
    PublishedAt:      publishedAt,
    Status:           status,
  }
  err = r.Db.Create(&entity).Error
  if err == nil {
    //data, _ := json.Marshal(map[string]interface{}{
    //  "id": id,
    //})
    //r.Nats.Publish(config.NATS_TIKTOK3_POSTS_CREATE, data)
    //r.Nats.Flush()
  }
  return
}

func (r *PostsRepository) Update(post *j7tu.Post, column string, value interface{}) (err error) {
  r.Db.Model(&post).Update(column, value)
  return nil
}

func (r *PostsRepository) Updates(post *j7tu.Post, values map[string]interface{}) (err error) {
  err = r.Db.Model(&post).Updates(values).Error
  if err == nil {
    //data, _ := json.Marshal(map[string]interface{}{
    //  "id": post.ID,
    //})
    //if status, ok := values["status"]; ok && status.(int) == 1 {
    //  r.Nats.Publish(config.NATS_TIKTOK3_POSTS_CREATE, data)
    //  r.Nats.Flush()
    //}
  }
  return nil
}
