package j7tu

type ApiResponse struct {
  Code    int    `json:"code"`
  Message string `json:"message,omitempty"`
  Data    string `json:"data,omitempty"`
}

type TagsListingsResponse struct {
  Data []*TabItem `json:"dtlist"`
}

type TabItem struct {
  Title string     `json:"name"`
  List  []*TagItem `json:"tags"`
}

type TagItem struct {
  Title string `json:"name"`
}

type PostDayResponse struct {
  Data *DayData `json:"data"`
}

type DayData struct {
  Title string     `json:"article_top_text"`
  List  []*DayItem `json:"Info"`
}

type DayItem struct {
  ID               int64  `json:"id"`
  ModelId          int64  `json:"model_id"`
  SeriesId         int64  `json:"series_id,omitempty"`
  Vol              int64  `json:"vol,omitempty"`
  Author           string `json:"author"`
  Title            string `json:"title"`
  Intro            string `json:"description,omitempty"`
  Cover            string `json:"thumb"`
  DownloadsCount   int64  `json:"download_count"`
  CollectionsCount int64  `json:"collection_number"`
  LikesCount       int64  `json:"like_number"`
  RepliesCount     int64  `json:"reply_counts"`
  CommentsCount    int64  `json:"comment,omitempty"`
  ViewsCount       int64  `json:"views,omitempty"`
  PublishedAt      string `json:"published_at,omitempty"`
}

type PostListingsResponse struct {
  Data []*PostItem `json:"data"`
}

type PostDetailResponse struct {
  Data *PostItem `json:"data"`
}

type CommentListingsResponse struct {
  Data []*CommentItem `json:"data"`
}

type CommentItem struct {
  ID            int64           `json:"id"`
  ReplyID       int64           `json:"reply_id"`
  Uid           int64           `json:"user_id"`
  Author        string          `json:"author"`
  Avatar        string          `json:"avatar"`
  Sex           int             `json:"sex,string"`
  Content       string          `json:"text,omitempty"`
  Images        []*CommentImage `json:"images,omitempty"`
  LikesCount    int64           `json:"likes"`
  DislikesCount int64           `json:"dislikes"`
  RepliesCount  int64           `json:"reply_count"`
  CommentsCount int64           `json:"comment,omitempty"`
  ViewsCount    int64           `json:"views,omitempty"`
  PublishedAt   string          `json:"created_at"`
}

type CommentImage struct {
  Url string `json:"image_path"`
}

type PostItem struct {
  ID               int64    `json:"id"`
  SeriesId         int64    `json:"series_id,omitempty"`
  Vol              int64    `json:"vol,omitempty"`
  Author           string   `json:"author"`
  Title            string   `json:"title"`
  Intro            string   `json:"description,omitempty"`
  Content          string   `json:"content,omitempty"`
  Audio            string   `json:"video,omitempty"`
  Cover            string   `json:"thumb"`
  Tags             []string `json:"tags,omitempty"`
  DownloadsCount   int64    `json:"download_count"`
  CollectionsCount int64    `json:"collection_number"`
  LikesCount       int64    `json:"like_number"`
  RepliesCount     int64    `json:"reply_counts"`
  CommentsCount    int64    `json:"comment,omitempty"`
  ViewsCount       int64    `json:"views,omitempty"`
  PublishedAt      string   `json:"published_at,omitempty"`
}

type MediaItem struct {
  Url  string `json:"media_url_full"`
  Type int    `json:"type"`
}

type TopicItem struct {
  Name string `json:"name"`
}

type UserItem struct {
  ID       int64  `json:"uid"`
  Nickname string `json:"nickname"`
}
