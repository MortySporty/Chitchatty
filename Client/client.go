package main

import (
	proto "ITUserver/grpc"
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.NewClient("localhost:8000", grpc.WithTransportCredentials(insecure.NewCredentials()))

	if err != nil {
		log.Fatalf("Count not connect")
	}

	client := proto.NewITUDatabaseClient(conn)

	if err != nil {
		log.Fatalf("WE DID NOT RECIEVE OR FAILED TO SEND")
	}

	// send
	bla := []string{"2"}
	client.ClientSend(context.Background(), &proto.Message{Message: bla})

	for {
		// recieve from server
		messages, err := client.ServerSend(context.Background(), &proto.Empty{})
		if err != nil {
		}

		time.Sleep(2 * time.Second)

		// print from messages in server
		for _, message := range messages.Message {
			log.Println(" - " + message)
		}
	}
}
