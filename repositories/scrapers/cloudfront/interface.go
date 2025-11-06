package cloudfront

type ApiResponse struct {
  Code int `json:"code"`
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
  List []*PostItem `json:"list"`
}

type PostDetailResponse struct {
  Data *PostDetailData `json:"data"`
}

type PostDetailData struct {
  Row *PostItem `json:"detail"`
}

type PostItem struct {
  ID             int64     `json:"id,string"`
  Uid            int64     `json:"userid,string"`
  Title          string    `json:"title"`
  Content        string    `json:"info"`
  Cover          string    `json:"img"`
  Video          string    `json:"video"`
  Images         string    `json:"imgs"`
  ViewsCount     int64     `json:"jilu,string"`
  LikesCount     int64     `json:"dianzan,string"`
  FavoritesCount int64     `json:"hot,string"`
  CommentsCount  int64     `json:"plnum,string"`
  User           *UserItem `json:"user"`
}

type UserItem struct {
  ID       int64  `json:"userid,string"`
  Nickname string `json:"name"`
}
