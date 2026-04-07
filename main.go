package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

var (
	mode     = flag.String("mode", "client", "Run mode: server or client")
	address  = flag.String("addr", "localhost:8080", "Address of the server")
	username = flag.String("username", "anonymous", "Username for the client")
)

// Server components
var (
	upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true // Allow all origins for simplicity
		},
	}
	clients   = make(map[*websocket.Conn]string)
	clientsMu sync.Mutex
	broadcast = make(chan Message)
)

type Message struct {
	Username  string `json:"username"`
	Text      string `json:"text"`
	Timestamp string `json:"timestamp"`
}

func main() {
	flag.Parse()

	if *mode == "server" {
		startServer()
	} else if *mode == "client" {
		startClient()
	} else {
		log.Fatalf("Invalid mode: %s. Use 'server' or 'client'", *mode)
	}
}

// ----------------- SERVER -----------------

func startServer() {
	http.HandleFunc("/ws", handleConnections)

	// Start a goroutine to handle broadcasting messages to clients
	go handleMessages()

	fmt.Printf("Chat server starting on ws://%s/ws\n", *address)
	err := http.ListenAndServe(*address, nil)
	if err != nil {
		log.Fatal("ListenAndServe: ", err)
	}
}

func handleConnections(w http.ResponseWriter, r *http.Request) {
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Error upgrading connection: %v", err)
		return
	}
	defer ws.Close()

	// Initial message processing or handshake could go here
	// For now, handle as generic connection
	clientsMu.Lock()
	clients[ws] = "" // Username is set on first specific message or handled later
	clientsMu.Unlock()

	for {
		var msg Message
		err := ws.ReadJSON(&msg)
		if err != nil {
			log.Printf("Client disconnected")
			clientsMu.Lock()
			delete(clients, ws)
			clientsMu.Unlock()
			break
		}
		// Send message to the broadcast channel
		broadcast <- msg
	}
}

func handleMessages() {
	for {
		// Grab the next message from the broadcast channel
		msg := <-broadcast

		clientsMu.Lock()
		for client := range clients {
			err := client.WriteJSON(msg)
			if err != nil {
				log.Printf("Error writing json: %v", err)
				client.Close()
				delete(clients, client)
			}
		}
		clientsMu.Unlock()
	}
}

// ----------------- CLIENT -----------------

func startClient() {
	u := url.URL{Scheme: "ws", Host: *address, Path: "/ws"}
	fmt.Printf("Connecting to %s as user %s...\n", u.String(), *username)

	c, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		log.Fatal("Dial error: ", err)
	}
	defer c.Close()

	// Goroutine to receive messages and print to terminal
	go func() {
		for {
			var msg Message
			err := c.ReadJSON(&msg)
			if err != nil {
				log.Println("Disconnected from server.") // e.g. server shut down
				os.Exit(0)
			}
			// Only print messages from other users
			if msg.Username != *username {
				// \r\033[K clears the current line so the "> " prompt is overwritten cleanly
				fmt.Printf("\r\033[K[%s] %s: %s\n> ", msg.Timestamp, msg.Username, msg.Text)
			}
		}
	}()

	// Loop to read user input from standard input
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("> ")
	for scanner.Scan() {
		text := scanner.Text()
		text = strings.TrimSpace(text)

		if text == "/quit" {
			return
		}

		if text == "" {
			fmt.Print("> ")
			continue
		}

		msg := Message{
			Username:  *username,
			Text:      text,
			Timestamp: time.Now().Format("15:04:05"),
		}

		err = c.WriteJSON(msg)
		if err != nil {
			log.Println("Write error:", err)
			return
		}

		// Clear prompt since it jumps when user typing anyway, or leave it for the next lines
		fmt.Print("> ")
	}

	if err := scanner.Err(); err != nil {
		log.Fatal("Scanner error: ", err)
	}
}
