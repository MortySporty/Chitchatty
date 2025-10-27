:::: Chit Chat ::::

To run the system first a connection must be established to the server via the command go run server.go from the server directory.

In another terminal window a client can now connect to the server via go run client.go.
The user will now be prompted to write a username in the command line, doing so will add that username to the client and send a message to the server stating that the chosen username has joined the chat and the logical timestamp.

To type messages to the server a user simply types the message into the command line and the message will be displayed in the chat along with the logical timestamp.

To leave the chat a user must type 'quit'. This sends a message to the server stating that the user has left the chat and the user will be prompted for a new username if they wish to rejoin the chat.
