package main

import (
	proto "ITUserver/grpc"
	"bufio"
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"sort"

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
	newTuple := tuples{
		text:      msg.Message,
		timeStamp: msg.Tick,
	}

	s.messages = append(s.messages, newTuple)

	// Maintain Lamport global tick properly
	oldTick := s.globalTick
	if s.globalTick < msg.Tick {
		s.globalTick = msg.Tick
	}

	log.Printf("[Server] EVENT=TickUpdate OldTick=%d NewTick=%d", oldTick, s.globalTick)

	sort.Slice(s.messages, func(i, j int) bool {
		return s.messages[i].timeStamp < s.messages[j].timeStamp
	})

	return &proto.Empty{}, nil
}

func (s *ITU_databaseServer) ServerSend(ctx context.Context, in *proto.Empty) (*proto.Message, error) {
	var allMessages []string
	for _, t := range s.messages {
		allMessages = append(allMessages, t.text...) // Sender kun beskeder
	}

	log.Printf("[Server] EVENT=Broadcast MessageCount=%d GlobalTick=%d", len(allMessages), s.globalTick)

	return &proto.Message{
		Message: allMessages,
		Tick:    s.globalTick,
	}, nil
}

func main() {
	server := &ITU_databaseServer{messages: []tuples{}}
	go server.shutdown()
	server.start_server()
}

func (s *ITU_databaseServer) start_server() {

	grpcserver := grpc.NewServer()
	listener, err := net.Listen("tcp", ":8080")

	if err != nil {
		log.Fatalf("SERVER WONT WORK", err)
	}

	log.Printf("[Server] EVENT=Startup Status=OK Port=8080 GlobalTick=%d", s.globalTick)

	proto.RegisterITUDatabaseServer(grpcserver, s)

	err = grpcserver.Serve(listener)
}

func (s *ITU_databaseServer) shutdown() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Input 'quit' to exit the server")

	for {
		scanner.Scan()
		input := scanner.Text()

		if input == "quit" {
			log.Printf("[Server] EVENT=Shutdown Status=OK UserInitiated=True GlobalTick=%d", s.globalTick)
			os.Exit(0)
		}
	}
}
