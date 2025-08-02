package main
import(
	pb "github.com/its-shashankY/grpc/proto"
	"context"
	"errors"
)

func (s *helloServer) SayHello(ctx context.Context, req *pb.NoParam) (*pb.HelloResponse, error){
	return &pb.HelloResponse{
		Messages: "Hello",
	}, nil
}


func (s *helloServer) sayHelloServerStreaming(req *pb.NameList, stream*pb.GreetService_SayHelloServerStreamingServer) error{
	log.Printf("Req Names: %v", rew.NameList);
	for _, names := range req.Messages {
	    res:= &pb.HelloResponse{
			Messages: "hello"+names,
		}
		if err:= stream.Send(res); err!=nil {
			return err
		}
	}
	return nil
}