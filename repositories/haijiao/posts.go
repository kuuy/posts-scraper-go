package haijiao

import (
  "errors"
  "fmt"

  "github.com/nats-io/nats.go"
  "github.com/rs/xid"
  "gorm.io/gorm"

  models "scraper.local/posts/models/haijiao"
)

type PostsRepository struct {
  Db   *gorm.DB
  Nats *nats.Conn
}

func (r *PostsRepository) Count(conditions map[string]interface{}) int64 {
  var total int64
  query := r.Db.Model(&models.Post{})
  if _, ok := conditions["status"]; ok {
    query.Where("status", conditions["status"].(int))
  } else {
    query.Where("status IN (1,2,3)")
  }
  query.Count(&total)
  return total
}

func (r *PostsRepository) Listings(conditions map[string]interface{}, current int, pageSize int) []*models.Post {
  var posts []*models.Post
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

func (r *PostsRepository) Uids() (uids []int64) {
  r.Db.Model(&models.Post{}).Distinct().Pluck("uid", &uids)
  return
}

func (r *PostsRepository) Find(id string) (entity *models.Post, err error) {
  err = r.Db.First(&entity, "id=?", id).Error
  return
}

func (r *PostsRepository) Get(sourceID int64) (entity *models.Post, err error) {
  err = r.Db.Where("source_id", sourceID).Take(&entity).Error
  return
}

func (r *PostsRepository) Ranking(
  fields []string,
  conditions map[string]interface{},
  sortField string,
  sortType int,
  limit int,
) []*models.Post {
  var posts []*models.Post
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
  var entity *models.Post
  result := r.Db.Where("source_id", sourceID).Take(&entity)
  if errors.Is(result.Error, gorm.ErrRecordNotFound) {
    return false
  }
  return true
}

func (r *PostsRepository) Create(
  channelId int64,
  sourceId int64,
  uid int64,
  author string,
  title string,
  status int,
) (id string, err error) {
  id = xid.New().String()
  entity := &models.Post{
    ID:        id,
    ChannelId: channelId,
    SourceId:  sourceId,
    Uid:       uid,
    Author:    author,
    Title:     title,
    Status:    status,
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

func (r *PostsRepository) Update(post *models.Post, column string, value interface{}) (err error) {
  r.Db.Model(&post).Update(column, value)
  return nil
}

func (r *PostsRepository) Updates(post *models.Post, values map[string]interface{}) (err error) {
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
