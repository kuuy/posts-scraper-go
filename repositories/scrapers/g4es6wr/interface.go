package g4es6wr

type ApiResponse struct {
  Code int    `json:"errcode"`
  Data string `json:"data,omitempty"`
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

type PostListingsResponse struct {
  Data *PostListingsData `json:"data"`
}

type PostListingsData struct {
  List []*PostItem `json:"post"`
}

type PostDetailResponse struct {
  Data *PostDetailData `json:"data"`
}

type PostDetailData struct {
  Row *PostItem `json:"data"`
}

type PostItem struct {
  ID             int64        `json:"id"`
  Title          string       `json:"title"`
  Content        string       `json:"content"`
  Cover          string       `json:"img"`
  Medias         []*MediaItem `json:"medias"`
  LikesCount     int64        `json:"like_num"`
  FavoritesCount int64        `json:"favorite_num"`
  CommentsCount  int64        `json:"comment_num"`
  Topic          *TopicItem   `json:"topic"`
  User           *UserItem    `json:"user,omitempty"`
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
