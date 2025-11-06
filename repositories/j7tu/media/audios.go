package media

import (
  "context"
  "fmt"

  "github.com/go-redis/redis/v8"
  "gorm.io/gorm"

  models "scraper.local/posts/models/j7tu/media"
)

type AudiosRepository struct {
  Db  *gorm.DB
  Rdb *redis.Client
  Ctx context.Context
}

func (r *AudiosRepository) Count(conditions map[string]interface{}) int64 {
  var total int64
  query := r.Db.Model(&models.Audio{})
  if _, ok := conditions["status"]; ok {
    query.Where("status", conditions["status"].(int))
  } else {
    query.Where("status=1")
  }
  query.Count(&total)
  return total
}

func (r *AudiosRepository) Listings(conditions map[string]interface{}, current int, pageSize int) []*models.Audio {
  var audios []*models.Audio
  query := r.Db.Select([]string{
    "id",
    "url",
    "mime",
    "size",
    "node",
    "filehash",
    "extension",
    "timestamp",
  })
  if _, ok := conditions["width"]; ok {
    query.Where("width=?", conditions["width"].(int))
  }
  if _, ok := conditions["is_synced"]; ok {
    query.Where("is_synced", conditions["is_synced"].(bool))
  }
  if _, ok := conditions["status"]; ok {
    query.Where("status", conditions["status"].(int))
  } else {
    query.Where("status=1")
  }
  query.Order("timestamp desc")
  query.Offset((current - 1) * pageSize).Limit(pageSize).Find(&audios)
  return audios
}

func (r *AudiosRepository) Ranking(
  fields []string,
  conditions map[string]interface{},
  sortField string,
  sortType int,
  limit int,
) []*models.Audio {
  var audios []*models.Audio
  query := r.Db.Select(fields)
  if _, ok := conditions["ids"]; ok {
    query.Where("id IN ?", conditions["ids"].([]string))
  }
  if _, ok := conditions["node"]; ok {
    query.Where("node", conditions["node"].(int))
  }
  if _, ok := conditions["is_synced"]; ok {
    query.Where("is_synced", conditions["is_synced"].(bool))
  }
  if _, ok := conditions["status"]; ok {
    query.Where("status", conditions["status"].(int))
  } else {
    query.Where("status=1")
  }
  if sortType == 1 {
    query.Order(fmt.Sprintf("%v ASC", sortField))
  } else if sortType == -1 {
    query.Order(fmt.Sprintf("%v DESC", sortField))
  }
  query.Limit(limit).Find(&audios)
  return audios
}

func (r *AudiosRepository) Find(id string) (audio *models.Audio, err error) {
  err = r.Db.First(&audio, "id=?", id).Error
  return
}

func (r *AudiosRepository) Get(url string, urlSha1 string) (audio *models.Audio, err error) {
  err = r.Db.Where("url_sha1=? AND url=?", urlSha1, url).Take(&audio).Error
  return
}

func (r *AudiosRepository) IsExists(url string, urlSha1 string) bool {
  var audio models.Audio
  err := r.Db.Where("url_sha1=? AND url=?", urlSha1, url).Take(&audio).Error
  if err != nil {
    return false
  }
  return true
}

func (r *AudiosRepository) Update(audio *models.Audio, column string, value interface{}) (err error) {
  r.Db.Model(&audio).Update(column, value)
  return nil
}

func (r *AudiosRepository) Updates(audio *models.Audio, values map[string]interface{}) (err error) {
  r.Db.Model(&audio).Updates(values)
  return nil
}

func (r *AudiosRepository) Delete(audio *models.Audio) (err error) {
  r.Db.Delete(&audio)
  return nil
}
