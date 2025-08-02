package main


import (
	"net"
	"log"
	"google.golang.org/grpc"
	pb "github.com/its-shashankY/grpc/proto"
)

type helloServer struct{
   pb.GreetServiceServer
}

func main(){
	lis, err:= net.Listen("tcp", ":8000")
	if err!=nil {
		log.Fatalf("Failed to start the server %v", err)
		return
	}
	grpcServer:= grpc.NewServer()
	//pb refers to greet.pg.go file in the proto/greet file
	pb.RegisterGreetServiceServer(grpcServer, &helloServer{})
	log.Printf("Server Started at %v", lis.Addr())
	if err=grpcServer.Serve(lis); err!=nil {
		log.Fatalf("FAILED TO START: %v", err)
	}
}


