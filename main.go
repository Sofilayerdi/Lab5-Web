package main

import (
	"bufio"
	"database/sql"
	"log"
	"net"
	"strconv"
	"strings"

	_ "modernc.org/sqlite"
)

func router(conn net.Conn, db *sql.DB) {
	defer conn.Close()

	reader := bufio.NewReader(conn)

	requestLine, _ := reader.ReadString('\n')

	parts := strings.Fields(requestLine)

	method := parts[0]
	path := parts[1]

	var contentLength int

	for {
		line, _ := reader.ReadString('\n')

		if strings.HasPrefix(line, "Content-Length:") {
			lengthStr := strings.TrimSpace(strings.TrimPrefix(line, "Content-Length:"))
			contentLength, _ = strconv.Atoi(lengthStr)
		}

		if line == "\r\n" {
			break
		}
	}

	switch {
	case path == "/" && method == "GET":
		getIndex(conn, db)

	case path == "/script.js":
		getScript(conn, db)

	case path == "/create" && method == "GET":
		getForm(conn)

	case path == "/create" && method == "POST":
		getForm(conn)

	default:
		response := "HTTP/1.1 404 Not Found\r\n" +
			"Content-Type: text/plain\r\n" +
			"Content-Length: 13\r\n" +
			"Connection: close\r\n" +
			"\r\n" +
			"404 Not Found"
		conn.Write([]byte(response))
	}

}

func main() {
	listener, _ := net.Listen("tcp", ":8080")
	defer listener.Close()

	db, _ := sql.Open("sqlite", "file:series.db")
	defer db.Close()

	log.Print("listening to port 8080")

	for {
		conn, _ := listener.Accept()
		go router(conn, db)
	}
}
