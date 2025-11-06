package cloudfront

import (
  "github.com/nats-io/nats.go"
  "github.com/rs/xid"
  "gorm.io/gorm"

  models "scraper.local/posts/models/cloudfront"
)

type TagsRepository struct {
  Db   *gorm.DB
  Nats *nats.Conn
}

func (r *TagsRepository) All() []*models.Tag {
  var tags []*models.Tag
  r.Db.Model(models.Tag{}).Select("category", "title").Find(&tags)
  return tags
}

func (r *TagsRepository) Get(title string) (entity *models.Tag, err error) {
  err = r.Db.Where("title", title).Take(&entity).Error
  return
}

func (r *TagsRepository) Create(category string, title string) (id string, err error) {
  id = xid.New().String()
  entity := &models.Tag{
    ID:       id,
    Category: category,
    Title:    title,
  }
  err = r.Db.Create(&entity).Error
  return
}

func (r *TagsRepository) Update(feed *models.Tag, column string, value interface{}) (err error) {
  r.Db.Model(&feed).Update(column, value)
  return nil
}

func (r *TagsRepository) Updates(feed *models.Tag, values map[string]interface{}) (err error) {
  err = r.Db.Model(&feed).Updates(values).Error
  if err == nil {
    //data, _ := json.Marshal(map[string]interface{}{
    //  "id": feed.ID,
    //})
    //if status, ok := values["status"]; ok && status.(int) == 1 {
    //  r.Nats.Publish(config.NATS_TVDY_MOVIES_CREATE, data)
    //  r.Nats.Flush()
    //}
  }
  return nil
}
