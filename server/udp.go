package server

import (
	"fmt"
	"log"
	"net"
	"strings"

	"pi-zero-cec/cec"
)

func Listen(port int) (net.PacketConn, error) {
	return net.ListenPacket("udp", fmt.Sprintf(":%d", port))
}

func Serve(conn net.PacketConn, config *cec.Config) error {
	buf := make([]byte, 1024)
	for {
		n, addr, err := conn.ReadFrom(buf)
		if err != nil {
			return err
		}

		commandText := string(buf[:n])
		log.Printf("[udp] %s -> %q", addr, commandText)

		result := cec.Send(commandText, config)

		var reply string
		if result.Ok {
			reply = fmt.Sprintf("OK %s", commandText)
		} else {
			reply = fmt.Sprintf("ERR %s: %s", commandText, strings.TrimSpace(result.Stderr))
		}

		if _, err := conn.WriteTo([]byte(reply), addr); err != nil {
			log.Printf("[udp] failed to send reply: %v", err)
		}
	}
}
