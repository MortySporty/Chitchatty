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
	defer group.Done()

	var lastSeen int

	for {
		messageReceived, err := client.ServerSend(context.Background(), &proto.Empty{})
		if err != nil {
			log.Println("Error receiving:", err)
			time.Sleep(2 * time.Second)
			continue
		}

		messages := messageReceived.Message
		globalTick := messageReceived.Tick

		// Print new messages
		if lastSeen < len(messages) {
			newMessages := messages[lastSeen:]
			for _, msg := range newMessages {
				log.Println(" - " + msg)
			}
			lastSeen = len(messages)
		}

		// Update local clock from server tick
		clock.UpdateClock(globalTick)

		time.Sleep(2 * time.Second)
	}
}

func send(client proto.ITUDatabaseClient, clientName string, clock *Clock) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		scanner.Scan()
		input := scanner.Text()

		if input == "quit" {
			clock.Increment()
			client.ClientSend(context.Background(), &proto.Message{
				Message: []string{fmt.Sprintf("%s QUIT THE CHAT (LOGICAL TIME: %d)", clientName, clock.GetTime())},
				Tick:    clock.GetTime(),
			})
			os.Exit(0)
		}

		// Increment clock BEFORE sending
		clock.Increment()
		msgText := fmt.Sprintf("%s: %s (LOGICAL TIME: %d)", clientName, input, clock.GetTime())

		client.ClientSend(context.Background(), &proto.Message{
			Message: []string{msgText},
			Tick:    clock.GetTime(),
		})
	}
}

func createUser(client proto.ITUDatabaseClient, clock *Clock) string {
	fmt.Print("Enter Username: ")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	username := scanner.Text()

	// Get current server tick to sync clock
	messageReceived, err := client.ServerSend(context.Background(), &proto.Empty{})
	if err != nil {
		log.Println("Error receiving:", err)
	} else {
		clock.UpdateClock(messageReceived.Tick)
	}

	// Increment before sending join message
	clock.Increment()
	msg := fmt.Sprintf("%s JOINED THE CHAT AT LOGICAL TIME: %d", username, clock.GetTime())

	client.ClientSend(context.Background(), &proto.Message{
		Message: []string{msg},
		Tick:    clock.GetTime(),
	})

	return username
}
