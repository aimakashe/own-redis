package main

import (
	"flag"
	"fmt"
	"log"
	"net"
)

func main() {
	// Обработка --help
	help := flag.Bool("help", false, "Show this screen")
	port := flag.Int("port", 8080, "Port number")
	flag.Parse()

	if *help {
		fmt.Println(`Own Redis

Usage:
  own-redis [--port <N>]
  own-redis --help

Options:
  --help       Show this screen.
  --port N     Port number.`)
		return
	}

	addr := fmt.Sprintf("0.0.0.0:%d", *port)
	udpAddr, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		log.Fatalf("Failed to resolve UDP address: %v", err)
	}

	conn, err := net.ListenUDP("udp", udpAddr)
	if err != nil {
		log.Fatalf("Failed to listen on UDP port: %v", err)
	}
	defer conn.Close()

	log.Printf("UDP server listening on %s\n", addr)

	buf := make([]byte, 1024)

	for {
		n, remoteAddr, err := conn.ReadFromUDP(buf)
		if err != nil {
			log.Printf("Error reading UDP message: %v", err)
			continue
		}

		go handleRequest(conn, remoteAddr, buf[:n])
	}
}
