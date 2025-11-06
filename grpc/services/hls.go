package services

import (
  "context"
  "fmt"
  "math"
  "os"

  "google.golang.org/grpc"
  "google.golang.org/grpc/credentials/insecure"
  "scraper.local/posts/grpc/hls"
)

type Hls struct {
  Ctx       context.Context
  HlsClient hls.HlsClient
}

func (srv *Hls) Client() hls.HlsClient {
  if srv.HlsClient == nil {
    conn, err := grpc.Dial(
      fmt.Sprintf("%v:%v", os.Getenv("HLS_GRPC_HOST"), os.Getenv("HLS_GRPC_PORT")),
      grpc.WithTransportCredentials(insecure.NewCredentials()),
      grpc.WithDefaultCallOptions(
        grpc.MaxCallRecvMsgSize(math.MaxInt64),
        grpc.MaxCallSendMsgSize(math.MaxInt64),
      ),
    )
    if err != nil {
      panic(err.Error())
    }
    srv.HlsClient = hls.NewHlsClient(conn)
  }
  return srv.HlsClient
}

func (srv *Hls) Decrypt(key, iv, ciphertext []byte) (r *hls.DecryptReply, err error) {
  return srv.Client().Decrypt(srv.Ctx, &hls.DecryptRequest{Key: key, Iv: iv, Ciphertext: ciphertext})
}
