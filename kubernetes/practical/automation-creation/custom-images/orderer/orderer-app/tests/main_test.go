package tests

import (
	"context"
	"log"
	"net"
	pf "orderer-grpc-server/protofiles"
	pfImpl "orderer-grpc-server/server/ordererServerImpl"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

var Client pf.OrdererGrpcServerClient

func TestMain(t *testing.M) {
	// ? Create server
	server := grpc.NewServer()
	defer server.Stop()
	lis := bufconn.Listen(1920 * 1920)
	defer lis.Close()
	pf.RegisterOrdererGrpcServerServer(server, &pfImpl.OrdererSv{})
	go func() {
		err := server.Serve(lis)
		if err != nil {
			log.Fatalf("Server failed to make the listening %v", err)
		}
	}()
	//? Create a client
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
	Client = pf.NewOrdererGrpcServerClient(conn)
	t.Run()
}
