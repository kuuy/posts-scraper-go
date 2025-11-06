package haijiao

type ApiResponse struct {
  Code    int    `json:"errorCode"`
  Message string `json:"message,omitempty"`
  Success bool   `json:"success,omitempty"`
  Data    string `json:"data,omitempty"`
}

type PostListingsResponse struct {
  Page *PageItem   `json:"page"`
  Data []*PostItem `json:"results"`
}

type PageItem struct {
  Total int `json:"total"`
}

type PostItem struct {
  ID      int64        `json:"topicId"`
  Channel *ChannelItem `json:"node,omitempty"`
  User    *UserItem    `json:"user,omitempty"`
  Title   string       `json:"title"`
}

type UserItem struct {
  ID       int64  `json:"id"`
  Nickname string `json:"nickname,omitempty"`
}

type ChannelItem struct {
  ID    int64  `json:"nodeId"`
  Title string `json:"name"`
}
