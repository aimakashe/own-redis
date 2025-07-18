package internal

import (
	"fmt"
	"net"
	"strings"
)

// пока только заглушка на команды
func handleRequest(conn *net.UDPConn, addr *net.UDPAddr, msg []byte) {
	input := strings.TrimSpace(string(msg))
	command := strings.ToLower(input)

	switch command {
	case "ping":
		conn.WriteToUDP([]byte("PONG"), addr)
	default:
		response := fmt.Sprintf("(error) unknown command '%s'", input)
		conn.WriteToUDP([]byte(response), addr)
	}
}
