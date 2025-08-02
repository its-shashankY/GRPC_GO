
package main

import (
	pb "github.com/its-shashankY/grpc/proto"
	"context"
	"log"
	"time"
)

func callSayHello(client pb.GreetServiceClient){
	ctx, cancel:= context.WithTimeout(context.Background(), time.Second)
    defer cancel();
	res, err:= client.SayHello(ctx, &pb.NoParam{})
	if err!=nil {
		log.Printf("Could not Greet %v", err)
	}
	log.Printf("%s", res.Messages)
}


func CallsayHelloServerStreaming(client pb.GreetServiceClient,names *pb.NameList){
	res, err:= client.sayHelloServerStreaming(context.Background(),names)
}