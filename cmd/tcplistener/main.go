package main

import (
	"fmt"
	"log"
	"net"

	"github.com/mattnickolaus/http-from-tcp/internal/request"
)

// const inputFilePath = "./messages.txt"
const port = ":42069"

func main() {

	listener, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalf("Could not listen on port %s: %s\n", port, err)
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatalf("Could not accept connection: %s\n", err)
		}
		fmt.Println("Connection Accepted")

		req, err := request.RequestFromReader(conn)
		if err != nil {
			log.Fatalf("Could not get request from listner connection: %s\n", err)
		}

		fmt.Printf("Request line:\n")
		fmt.Printf("- Method: %s\n", req.RequestLine.Method)
		fmt.Printf("- Target: %s\n", req.RequestLine.RequestTarget)
		fmt.Printf("- Version: %s\n", req.RequestLine.HttpVersion)

		fmt.Println("Connection has been closed")
	}

}
