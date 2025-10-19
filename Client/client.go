package main

import (
	proto "ITUserver/grpc"
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.NewClient("localhost:8000", grpc.WithTransportCredentials(insecure.NewCredentials()))

	// WAIT GROUP
	group := sync.WaitGroup{}
	group.Add(10)

	if err != nil {
		log.Fatalf("Count not connect")
	}

	client := proto.NewITUDatabaseClient(conn)

	// CREATE CLOCK
	var clock = NewClock()
	// DET VAR HER VI NÅEDE TIL ------------------------------------------------------------------------

	// CREATE USER
	var ClientName = createUser(client, clock)

	if err != nil {
		log.Fatalf("WE DID NOT RECIEVE OR FAILED TO SEND")
	}

	go recieve(client, &group, ClientName, clock)
	go send(client, ClientName, clock)

	group.Wait()
}

func recieve(client proto.ITUDatabaseClient, group *sync.WaitGroup, ClientName string, clock *Clock) {
	for {
		// recieve from server

		messages, err := client.ServerSend(context.Background(), &proto.Empty{})
		if err != nil {
		}

		// print from messages in server
		for _, message := range messages.Message {
			log.Println(" - " + message)
		}

		time.Sleep(5 * time.Second)
		group.Done()
	}
}

func send(client proto.ITUDatabaseClient, ClientName string, clock *Clock) {
	for {
		Scanner := bufio.NewScanner(os.Stdin)
		Scanner.Scan()
		input := Scanner.Text()
		input = ClientName + ": " + input

		if input == "quit" {
			StringSplice := []string{}
			StringSplice = append(StringSplice, ClientName+" QUIT THE CHAT")
			client.ClientSend(context.Background(), &proto.Message{Message: StringSplice})
			os.Exit(0)
		}

		StringSplice := []string{}
		StringSplice = append(StringSplice, input)
		client.ClientSend(context.Background(), &proto.Message{Message: StringSplice})

	}
}

func createUser(client proto.ITUDatabaseClient, clock *Clock) string {
	fmt.Print("Enter Username: ")
	Scanner := bufio.NewScanner(os.Stdin)
	Scanner.Scan()
	username := Scanner.Text()
	StringSplice := []string{}
	StringSplice = append(StringSplice, username+" JOINED THE CHAT")
	clock.Increment()
	client.ClientSend(context.Background(), &proto.Message{
		Message: StringSplice,
		Tick:    clock.GetTime(),
	})

	return username
}
