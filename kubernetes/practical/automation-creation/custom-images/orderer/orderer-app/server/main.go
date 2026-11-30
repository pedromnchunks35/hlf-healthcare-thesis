package main;

import (
	"fmt"
	"log"
	"net"
	ps "orderer-grpc-server/protofiles"
	osImpl "orderer-grpc-server/server/ordererServerImpl"

	"google.golang.org/grpc"
)

type OrdererSys struct {
	*ps.UnimplementedOrdererGrpcServerServer
}

func main() {
	lis, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%v", 2000))
	if err != nil {
		log.Fatalf("Error listening to the server %v", err)
	}
	grpc := grpc.NewServer()
	ps.RegisterOrdererGrpcServerServer(grpc, &osImpl.OrdererSv{})
	log.Printf("Server starting at %v", lis.Addr())
	err = grpc.Serve(lis)
	if err != nil {
		log.Fatalf("Error making the server available: %v", err)
	}
}
