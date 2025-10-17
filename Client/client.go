package client

import (
	proto "ITUserver/grpc"
	"ITUserver/server"
	"bufio"
	"context"
	"fmt"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"log"
	"os"
	"sync"
	"time"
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
	slambertClock := server.NewClock()
	// DET VAR HER VI NÅEDE TIL ------------------------------------------------------------------------

	// CREATE USER
	var ClientName = createUser(client)

	if err != nil {
		log.Fatalf("WE DID NOT RECIEVE OR FAILED TO SEND")
	}

	go recieve(client, &group, ClientName)
	go send(client, ClientName)

	group.Wait()
}

func recieve(client proto.ITUDatabaseClient, group *sync.WaitGroup, ClientName string) {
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

func send(client proto.ITUDatabaseClient, ClientName string) {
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

func createUser(client proto.ITUDatabaseClient) string {
	fmt.Print("Enter Username: ")
	Scanner := bufio.NewScanner(os.Stdin)
	Scanner.Scan()
	username := Scanner.Text()

	StringSplice := []string{}
	StringSplice = append(StringSplice, username+" JOINED THE CHAT")
	client.ClientSend(context.Background(), &proto.Message{Message: StringSplice})

	return username
}
