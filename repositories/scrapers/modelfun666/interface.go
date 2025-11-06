package modelfun666

type ApiResponse struct {
  ErrorCode int    `json:"errcode"`
  Data      string `json:"data"`
  Timestamp int64  `json:"timestamp"`
  Sign      string `json:"sign"`
}

type PostListingsResponse struct {
  Data *PostListingsData `json:"data"`
}

type PostListingsData struct {
  List []*PostItem `json:"list"`
}

type PostDetailResponse struct {
  Data *PostDetailData `json:"data"`
}

type PostDetailData struct {
  Row *PostItem `json:"detail"`
}

type PostItem struct {
  ID             int64        `json:"id"`
  Uid            int64        `json:"uid"`
  Content        string       `json:"content"`
  Tags           []*TagItem   `json:"topic_info"`
  Media          []*MediaItem `json:"medias"`
  ViewsCount     int64        `json:"view_num"`
  LikesCount     int64        `json:"like_num"`
  FavoritesCount int64        `json:"favorite_num"`
  CommentsCount  int64        `json:"comment_num"`
  User           *UserItem    `json:"user"`
}

type TagItem struct {
  Title string `json:"title"`
}

type UserItem struct {
  ID       int64  `json:"uid"`
  Nickname string `json:"nickname"`
}

type MediaItem struct {
  Type    int    `json:"type"`
  Url     string `json:"media_url"`
  FullUrl string `json:"media_url_full"`
}
