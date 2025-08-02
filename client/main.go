

package main

import (
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	pb "github.com/its-shashankY/grpc/proto"
	"log"
)

func main(){
    conn, err:= grpc.Dial("localhost:8000", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err!=nil {
		log.Fatalf("did not connect %v", err)
		return
	}
	defer conn.Close()

	client:= pb.NewGreetServiceClient(conn)
	names:= &pb.NameList{
		Names: []string{"Akhil","Alice","BOB"}
	}

	callSayHello(client)
	CallsayHelloServerStreaming(client, names)
}