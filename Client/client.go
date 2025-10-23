package main

import (
	proto "ITUserver/grpc"
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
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
			time.Sleep(5 * time.Second)
			continue
		}

		messages := messageReceived.Message
		globaltick := messageReceived.Tick

		if lastSeen < len(messages) {
			newMessages := messages[lastSeen:]
			for _, message := range newMessages {
				log.Println(" - " + message)
			}
			lastSeen = len(messages)
		}

		clock.UpdateClock(globaltick)
		time.Sleep(2 * time.Second)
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
			client.ClientSend(context.Background(), &proto.Message{
				Message: StringSplice,
				Tick:    clock.GetTime(),
			})
			os.Exit(0)
		}

		StringSplice := []string{}
		StringSplice = append(StringSplice, input+"(LOGICAL TIME: "+strconv.Itoa(int(clock.GetTime()))+")")
		clock.Increment()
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
	messageReceived, err := client.ServerSend(context.Background(), &proto.Empty{})
	if err != nil {
		log.Println("Error receiving:", err)
		time.Sleep(5 * time.Second)
	}
	clock.UpdateClock(messageReceived.Tick)

	var StringSplice []string
	StringSplice = append(StringSplice, username+" JOINED THE CHAT AT LOGICAL TIME: "+strconv.Itoa(int(clock.GetTime())))
	client.ClientSend(context.Background(), &proto.Message{
		Message: StringSplice,
		Tick:    clock.GetTime(),
	})

	return username
}
