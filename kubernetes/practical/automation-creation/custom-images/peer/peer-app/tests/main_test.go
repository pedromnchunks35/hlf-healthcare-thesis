package tests

import (
	"context"
	"log"
	"net"
	pf "peer-server/protofiles"
	psImpl "peer-server/server/peerServerImpl"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

var Client pf.PeerServiceClient

func TestMain(t *testing.M) {
	server := grpc.NewServer()
	defer server.Stop()
	lis := bufconn.Listen(1920 * 1920)
	pf.RegisterPeerServiceServer(server, &psImpl.PeerServer{})
	go func() {
		err := server.Serve(lis)
		if err != nil {
			log.Fatalf("server lis error %v", err)
		}
	}()
	conn, err := grpc.DialContext(
		context.Background(),
		"",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, s string) (net.Conn, error) {
			return lis.Dial()
		}),
	)
	if err != nil {
		log.Fatalf("error making the dial %v", err)
	}
	Client = pf.NewPeerServiceClient(conn)
	t.Run()
}
