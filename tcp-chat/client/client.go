package main

import (
	"fmt"
	"net"
	"bufio"
	"os"
	"strings"
)

func main(){

	address := "localhost:8080"

	if len(os.Args) > 1 {
		address = os.Args[1]
	}


	conn, err := net.Dial("tcp", address)
	if err != nil {
		fmt.Println("Could not connect to server : ", err)
		os.Exit(1)
	}

	defer conn.Close()

	fmt.Printf("Connected to %s\n", address)
	fmt.Println("Commands: /list  /quit")
	fmt.Println("----------------------------------------")

	done := make(chan struct{})

	go recieveMessages(conn, done)

	sendMessages(conn, done)

	fmt.Println("\nDisconnected!")	
}

func recieveMessages(conn net.Conn , done chan struct{}){

		scanner := bufio.NewScanner(conn)
		for scanner.Scan(){
			text := scanner.Text()
			fmt.Printf("\r%-80s\n>", text)
		}

		fmt.Println("\r Seerver Closed the connection!")
		close(done)
}

func sendMessages(conn net.Conn, done chan struct{}){

		scanner := bufio.NewScanner(os.Stdin)

		fmt.Print("> ")

		for {
			if !scanner.Scan(){
				break
			}
			select {
				case <-done:
					return 
				default:
			}

			line := strings.TrimSpace(scanner.Text())
			if line == ""{
				fmt.Print("> ")
				continue
			}

			if line == "/quit"{
				fmt.Println("Goodbye!")
				return
			}

			_, err := fmt.Fprintf(conn, "%s\n", line)
			if err != nil {
				fmt.Println("Error Sending Message: " , err)
				return
			} 
			fmt.Print("> ")			
		}
	
}
