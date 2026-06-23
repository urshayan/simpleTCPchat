package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
)

type client struct {
	conn net.Conn
	send chan string
	username string 
}

type hub struct {
	clients map[*client]bool
	register chan *client
	unregister chan *client
	broadcast chan string

	listRequest chan chan []string
}

func newHub() *hub {
	return &hub{
		clients : make(map[*client]bool),
		register: make(chan *client),
		unregister: make(chan *client),
		broadcast: make(chan string),
		listRequest: make(chan chan []string),
	}
}

func (h *hub) run(){
	for {
		select {

			case c := <-h.register:
			h.clients[c] = true

			go func (name string){
							h.broadcast <- fmt.Sprintf("*** %s has joined the chat" , c.username)
			}(c.username)

			
			case c := <-h.unregister:
			if _, ok := h.clients[c]; ok {
				delete(h.clients, c)
				close(c.send)
				go func (name string){
						h.broadcast <- fmt.Sprintf("*** %s has left the chat" , c.username)	
				}(c.username)
		
			}

			case msg := <- h.broadcast:
				fmt.Println(msg)
				for c := range h.clients {
					select {
						case c.send <- msg:
						// message queued succesfillu
						default :
							delete(h.clients, c)
							close(c.send)
					}
				} 
				case responseCh := <-h.listRequest:
					names := make([]string, 0, len(h.clients))
					for c := range h.clients {
						names =  append(names, c.username)
					}
					responseCh <- names
		}
	}
}

func (h *hub) isUsernameTaken(username string) bool {
	responseCh := make(chan []string, 1)
	h.listRequest <- responseCh
	names := <-responseCh

	for _, name := range names {
		if strings.EqualFold(name,username){
			return true
		}
	}
	return false
}

func main(){


	listener, err := net.Listen("tcp",":8080")
	if err != nil {
		fmt.Println("Error starting server: ", err)
		os.Exit(1)
	}

	defer listener.Close()

	fmt.Println("Server Listening on 8080");

	h := newHub()
	go h.run()

	quit := make(chan os.Signal , 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	
	go func(){
		fmt.Println("Chat server started on :8080 (CTRL + C to stop)")
		for {
			conn, err := listener.Accept()
			if err != nil{
				select {
					case <-quit:
						return
					default:
						fmt.Println("ACCEPT ERROR: ", err)
						continue
				}
			}
			go handleClient(conn, h)
		}
			
	}()

	<-quit
	fmt.Println("\n Shutting Down Server...")

	h.broadcast <- "*** Server is shutting down , Tata"
	listener.Close()
	fmt.Println("Server Stopped")
	
  }

// go routine 
func handleClient(conn net.Conn , h *hub){

		fmt.Fprintf(conn, "Enter your username: ")

		scanner := bufio.NewScanner(conn)

		username := ""
		for scanner.Scan(){
			candidate := strings.TrimSpace(scanner.Text())
			if candidate == "" {
				fmt.Fprintf(conn, "username cannot be empty, Try again: ")
				continue
			}
			if h.isUsernameTaken(candidate){
				fmt.Fprintf(conn, "Username '%s' is taken. Try another: ", candidate)
				continue
			}	
			username = candidate
			break		
		}

		if username == ""{
			conn.Close()
			return 
		}		

	c := &client{conn : conn, send : make(chan string, 16), username: username,}

	fmt.Fprintf(conn, "Welcome, %s! Type a message and press Enter.\n", username)
	fmt.Fprintf(conn, "----------------------------------------\n")
	
	h.register <- c

	go writer(c)

	reader(c,h)

	h.unregister <- c
	
}

func reader(c *client, h *hub){
	defer c.conn.Close()
	scanner := bufio.NewScanner(c.conn)
	
	for scanner.Scan(){
		msg := strings.TrimSpace(scanner.Text())
		if msg == ""{
			continue
		}
		switch msg {
			case "/quit":
				return
			case "/list":
				responseCh := make(chan []string, 1)
				h.listRequest <- responseCh
				names := <-responseCh
				c.send <- fmt.Sprintf("Online (%d) : %s", len(names), strings.Join(names,", "))

				default:
					h.broadcast <- fmt.Sprintf("[%s]: %s", c.username, msg)
		}
	}
}

func writer(c *client){
	for msg := range c.send {
		fmt.Fprintf(c.conn, "%s\n", msg)
	}
}
