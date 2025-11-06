package modelfun666

import (
  "errors"
  "fmt"
  "time"

  "github.com/nats-io/nats.go"
  "github.com/rs/xid"
  "gorm.io/datatypes"
  "gorm.io/gorm"

  "scraper.local/posts/models/modelfun666"
)

type PostsRepository struct {
  Db   *gorm.DB
  Nats *nats.Conn
}

func (r *PostsRepository) Count(conditions map[string]interface{}) int64 {
  var total int64
  query := r.Db.Model(&modelfun666.Post{})
  if _, ok := conditions["status"]; ok {
    query.Where("status", conditions["status"].(int))
  } else {
    query.Where("status IN (1,2,3)")
  }
  query.Count(&total)
  return total
}

func (r *PostsRepository) Listings(conditions map[string]interface{}, current int, pageSize int) []*modelfun666.Post {
  var posts []*modelfun666.Post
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

func (r *PostsRepository) Find(id string) (entity *modelfun666.Post, err error) {
  err = r.Db.First(&entity, "id=?", id).Error
  return
}

func (r *PostsRepository) Get(sourceSlug string) (entity *modelfun666.Post, err error) {
  err = r.Db.Where("source_slug", sourceSlug).Take(&entity).Error
  return
}

func (r *PostsRepository) GetByPhoto(url string) (entity *modelfun666.Post, err error) {
  err = r.Db.Where(fmt.Sprintf("status IN (1,2,3) AND (cover='%s' OR photos::jsonb ? '%s')", url, url)).Take(&entity).Error
  return
}

func (r *PostsRepository) Ranking(
  fields []string,
  conditions map[string]interface{},
  sortField string,
  sortType int,
  limit int,
) []*modelfun666.Post {
  var posts []*modelfun666.Post
  query := r.Db.Select(fields)
  if _, ok := conditions["status"]; ok {
    query.Where("status", conditions["status"].(int))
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
  var entity *modelfun666.Post
  result := r.Db.Where("source_id", sourceID).Take(&entity)
  if errors.Is(result.Error, gorm.ErrRecordNotFound) {
    return false
  }
  return true
}

func (r *PostsRepository) Create(
  sourceSlug string,
  topic string,
  uid int64,
  author string,
  content string,
  cover string,
  photos []string,
  tags []string,
  viewsCount int64,
  likesCount int64,
  commentsCount int64,
  favoritesCount int64,
  addTime time.Time,
  status int,
) (id string, err error) {
  id = xid.New().String()
  entity := &modelfun666.Post{
    ID:             id,
    SourceSlug:     sourceSlug,
    Topic:          topic,
    Uid:            uid,
    Author:         author,
    Content:        content,
    Cover:          cover,
    Photos:         datatypes.NewJSONSlice(photos),
    Tags:           datatypes.NewJSONSlice(tags),
    ViewsCount:     viewsCount,
    LikesCount:     likesCount,
    CommentsCount:  commentsCount,
    FavoritesCount: favoritesCount,
    AddTime:        addTime,
    Status:         status,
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

func (r *PostsRepository) Update(post *modelfun666.Post, column string, value interface{}) (err error) {
  r.Db.Model(&post).Update(column, value)
  return nil
}

func (r *PostsRepository) Updates(post *modelfun666.Post, values map[string]interface{}) (err error) {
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
