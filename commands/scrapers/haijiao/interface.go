package haijiao

type MenuItem struct {
  NodeId   int64  `json:"nodeId"`
  ParentId int64  `json:"parentId"`
  Title    string `json:"name"`
}
