package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	address := "localhost:42069"

	udpAddr, err := net.ResolveUDPAddr("upd", address)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Could not resolve UDP address %s: %v", address, err)
		os.Exit(1)
	}

	conn, err := net.DialUDP("udp", nil, udpAddr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to dial UDP: %v", err)
		os.Exit(1)
	}
	defer conn.Close()

	fmt.Printf("Sending to %s. Type your message and press Enter to send. Press Ctrl+C to exit.\n", address)

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("> ")
		message, err := reader.ReadString('\n')
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to read string input: %v", err)
			os.Exit(1)
		}

		_, err = conn.Write([]byte(message))
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to write string over connection: %v", err)
			os.Exit(1)
		}

		fmt.Printf("Message sent: %s", message)

	}
}
