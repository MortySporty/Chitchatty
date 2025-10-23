package main

import (
	proto "ITUserver/grpc"
	"context"
	"fmt"
	"log"
	"net"
	"sort"
	"time"

	"google.golang.org/grpc"
)

type ITU_databaseServer struct {
	proto.UnimplementedITUDatabaseServer
	messages   []tuples
	globalTick int32
}

type tuples struct {
	text      []string
	timeStamp int32
}

func (s *ITU_databaseServer) ClientSend(ctx context.Context, msg *proto.Message) (*proto.Empty, error) {
	fmt.Println("Appending messages:", msg.Message)

	newTuple := tuples{
		text:      msg.Message,
		timeStamp: msg.Tick,
	}

	s.messages = append(s.messages, newTuple)

	s.globalTick = msg.Tick

	sort.Slice(s.messages, func(i, j int) bool {
		return s.messages[i].timeStamp < s.messages[j].timeStamp
	})

	log.Printf("[Server] Received msg '%v' at tick %d, new global tick = %d\n", msg.Message, msg.Tick, s.globalTick) //Debugging
	return &proto.Empty{}, nil
}

func (s *ITU_databaseServer) ServerSend(ctx context.Context, in *proto.Empty) (*proto.Message, error) {
	var allMessages []string
	for _, t := range s.messages {
		allMessages = append(allMessages, t.text...) // Sender kun beskeder
	}

	return &proto.Message{
		Message: allMessages,
		Tick:    s.globalTick,
	}, nil
}

func main() {
	server := &ITU_databaseServer{messages: []tuples{}}
	// go printMessages(server)
	server.start_server()
}

func (s *ITU_databaseServer) start_server() {
	grpcserver := grpc.NewServer()
	listener, err := net.Listen("tcp", ":8080")

	if err != nil {
		log.Fatalf("SERVER WONT WORK", err)
	}

	log.Println("Server Started")

	proto.RegisterITUDatabaseServer(grpcserver, s)

	err = grpcserver.Serve(listener)
}

func printMessages(server *ITU_databaseServer) {
	// This method is only for testing messages are recieved on server. Messages should NOT be displayed here
	for {
		fmt.Println(server.messages)

		time.Sleep(3 * time.Second)
	}
}
