package workers

import (
  "scraper.local/posts/common"
)

type Tasks struct {
  NatsContext *common.NatsContext
}

func NewTasks(natsContext *common.NatsContext) *Tasks {
  return &Tasks{
    NatsContext: natsContext,
  }
}

func (h *Tasks) Subscribe() error {
  return nil
}
