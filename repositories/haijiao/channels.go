package haijiao

import (
  "errors"
  "fmt"
  "github.com/nats-io/nats.go"
  "github.com/rs/xid"
  "gorm.io/gorm"

  "scraper.local/posts/models/haijiao"
)

type ChannelsRepository struct {
  Db   *gorm.DB
  Nats *nats.Conn
}

func (r *ChannelsRepository) Find(id string) (entity *haijiao.Channel, err error) {
  err = r.Db.First(&entity, "id=?", id).Error
  return
}

func (r *ChannelsRepository) Get(sourceID int64) (entity *haijiao.Channel, err error) {
  err = r.Db.Where("source_id", sourceID).Take(&entity).Error
  return
}

func (r *ChannelsRepository) Ranking(
  fields []string,
  conditions map[string]interface{},
  sortField string,
  sortType int,
  limit int,
) []*haijiao.Channel {
  var posts []*haijiao.Channel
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

func (r *ChannelsRepository) IsExists(sourceID int64) bool {
  var entity *haijiao.Channel
  result := r.Db.Where("source_id", sourceID).Take(&entity)
  if errors.Is(result.Error, gorm.ErrRecordNotFound) {
    return false
  }
  return true
}

func (r *ChannelsRepository) Create(
  parentId int64,
  sourceId int64,
  title string,
  page int,
  status int,
) (id string, err error) {
  id = xid.New().String()
  entity := &haijiao.Channel{
    ID:       id,
    ParentId: parentId,
    SourceId: sourceId,
    Title:    title,
    Page:     page,
    Status:   status,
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

func (r *ChannelsRepository) Update(post *haijiao.Channel, column string, value interface{}) (err error) {
  r.Db.Model(&post).Update(column, value)
  return nil
}

func (r *ChannelsRepository) Updates(post *haijiao.Channel, values map[string]interface{}) (err error) {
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
