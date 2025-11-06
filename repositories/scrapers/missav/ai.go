package missav

import (
  "gorm.io/datatypes"
  "gorm.io/gorm"
  "log"
  "scraper.local/posts/grpc/services"
  models "scraper.local/posts/models/missav"
  repositories "scraper.local/posts/repositories/missav"
)

type AiRepository struct {
  Db              *gorm.DB
  Service         *services.Ai
  PostsRepository *repositories.PostsRepository
}

func (r *AiRepository) Translate(post *models.Post) (err error) {
  contents := []string{
    post.Title,
    post.Content,
  }
  if len(post.Tags) > 0 {
    contents = append(contents, post.Tags...)
  }
  log.Println("content", post.SourceSlug, contents)
  reply, err := r.Service.Translate("en", "zh-CN", contents)
  if err != nil {
    return
  }
  log.Println("reply", post.SourceId, reply.Contents)
  values := map[string]interface{}{
    "title":   reply.Contents[0],
    "content": reply.Contents[1],
  }
  offset := len(values)
  if len(post.Tags) > 0 {
    values["tags"] = datatypes.NewJSONSlice(reply.Contents[offset : offset+len(post.Tags)])
    offset += len(post.Tags)
  }
  if post.Status == 1 {
    values["status"] = 2
  }
  log.Println("values", values)
  r.PostsRepository.Updates(post, values)
  return
}
