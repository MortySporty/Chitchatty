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
	conn, err := grpc.NewClient("localhost:8080", grpc.WithTransportCredentials(insecure.NewCredentials()))

	// WAIT GROUP
	group := sync.WaitGroup{}
	group.Add(10)

	if err != nil {
		log.Fatalf("Count not connect")
	}

	client := proto.NewITUDatabaseClient(conn)

	// CREATE CLOCK
	var clock = NewClock()

	// CREATE USER
	var ClientName = createUser(client, clock)

	if err != nil {
		log.Fatalf("WE DID NOT RECIEVE OR FAILED TO SEND")
	}

	go receive(client, &group, clock)
	go send(client, ClientName, clock)

	group.Wait()
}

func receive(client proto.ITUDatabaseClient, group *sync.WaitGroup, clock *Clock) {
	defer group.Done() // only once
	for {
		messageReceived, err := client.ServerSend(context.Background(), &proto.Empty{})
		if err != nil {
			log.Println("Error receiving:", err)
			time.Sleep(5 * time.Second)
			continue
		}

		if messageReceived == nil || messageReceived.Message == nil {
			time.Sleep(5 * time.Second)
			continue
		}

		messages := messageReceived.Message
		globaltick := messageReceived.Tick

		start := int(clock.GetTime())
		end := int(globaltick)
		if start < 0 {
			start = 0
		}
		if end > len(messages) {
			end = len(messages)
		}
		if start > end {
			start = end
		}

		for _, message := range messages[start:end] {
			log.Println(" - " + message)
		}

		clock.UpdateClock(globaltick)
		time.Sleep(5 * time.Second)
	}
}

func send(client proto.ITUDatabaseClient, ClientName string, clock *Clock) {
	fmt.Print("Welcome to ChitChat. Write 'quit' to exit\n")
	for {
		// scanner start
		Scanner := bufio.NewScanner(os.Stdin)
		fmt.Print("Write a message: ")
		Scanner.Scan()
		input := Scanner.Text()

		StringSplice := []string{}

		// quit logic
		if input == "quit" {
			fmt.Println("ChitChat was closed. Have a good day :)")

			StringSplice = append(StringSplice, ClientName+" QUIT THE CHAT")
			client.ClientSend(context.Background(), &proto.Message{
				Message: StringSplice,
				Tick:    clock.GetTime(),
			})
			os.Exit(0)
		}

		// post logic
		input = ClientName + ": " + input
		StringSplice = append(StringSplice, input)
		client.ClientSend(context.Background(), &proto.Message{
			Message: StringSplice,
			Tick:    clock.GetTime(),
		})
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
