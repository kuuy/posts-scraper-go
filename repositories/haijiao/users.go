package haijiao

import (
  "errors"
  "fmt"

  "github.com/nats-io/nats.go"
  "github.com/rs/xid"
  "gorm.io/gorm"

  models "scraper.local/posts/models/haijiao"
)

type UsersRepository struct {
  Db   *gorm.DB
  Nats *nats.Conn
}

func (r *UsersRepository) Uids(status int) (uids []int64) {
  r.Db.Model(&models.User{}).Select("uid").Where("status", status).Find(&uids)
  return
}

func (r *UsersRepository) Find(id string) (entity *models.User, err error) {
  err = r.Db.First(&entity, "id=?", id).Error
  return
}

func (r *UsersRepository) Get(uid int64) (entity *models.User, err error) {
  err = r.Db.Where("uid", uid).Take(&entity).Error
  return
}

func (r *UsersRepository) Ranking(
  fields []string,
  conditions map[string]interface{},
  sortField string,
  sortType int,
  limit int,
) []*models.User {
  var posts []*models.User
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

func (r *UsersRepository) IsExists(uid int64) bool {
  var entity *models.User
  result := r.Db.Where("uid", uid).Take(&entity)
  if errors.Is(result.Error, gorm.ErrRecordNotFound) {
    return false
  }
  return true
}

func (r *UsersRepository) Create(
  uid int64,
  page int,
  status int,
) (id string, err error) {
  id = xid.New().String()
  entity := &models.User{
    ID:     id,
    Uid:    uid,
    Page:   page,
    Status: status,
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

func (r *UsersRepository) Update(user *models.User, column string, value interface{}) (err error) {
  r.Db.Model(&user).Update(column, value)
  return nil
}

func (r *UsersRepository) Updates(user *models.User, values map[string]interface{}) (err error) {
  err = r.Db.Model(&user).Updates(values).Error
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
