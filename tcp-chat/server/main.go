package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main(){

	listener, err := net.Listen("tcp",":8080")
	if err != nil {
		fmt.Println("Error starting server: ", err)
		os.Exit(1)
	}

	defer listener.Close()

	fmt.Println("Server Listening on 8080");

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting connection", err)
			continue
		}
		fmt.Println("New Client  Connected ; ",  conn.RemoteAddr())
		go handleClient(conn)
		
	}
	
}


func handleClient(conn net.Conn){
	defer conn.Close()

	scanner := bufio.NewScanner(conn)

	for scanner.Scan(){
		message := scanner.Text()
		fmt.Printf("[%s]: %s\n", conn.RemoteAddr(), message)
	}

	fmt.Println("Client Disconnected", conn.RemoteAddr())
}
