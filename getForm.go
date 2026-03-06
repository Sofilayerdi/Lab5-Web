package main

import (
	"fmt"
	"net"
	"os"
)

func getForm(conn net.Conn) {

	file, err := os.ReadFile("create.html")
	if err != nil {
		response := "HTTP/1.1 500 Internal Server Error\r\n\r\n"
		conn.Write([]byte(response))
		return
	}

	contentLength := len(file)

	response := fmt.Sprintf(
		"HTTP/1.1 200 OK\r\n"+
			"Content-Type: text/html\r\n"+
			"Content-Length: %d\r\n"+
			"Connection: close\r\n"+
			"\r\n", contentLength)

	conn.Write([]byte(response))
	conn.Write(file)
}
