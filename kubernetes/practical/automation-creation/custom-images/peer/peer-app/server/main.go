package main

import (
	"fmt"
	"net"
	pf "peer-server/protofiles"
	psImpl "peer-server/server/peerServerImpl"

	"log"

	"google.golang.org/grpc"
)

func main() {
	lis, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%v", 2000))
	if err != nil {
		log.Fatalf("Error listening to the server %v", err)
	}
	grpc := grpc.NewServer()
	pf.RegisterPeerServiceServer(grpc, &psImpl.PeerServer{})
	log.Printf("Server starting at %v", lis.Addr())
	err = grpc.Serve(lis)
	if err != nil {
		log.Fatalf("Error making the server available: %v", err)
	}
}
