package main

import (
	"bufio"
	"database/sql"
	"log"
	"net"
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

	for {
		line, _ := reader.ReadString('\n')

		if line == "\r\n" {
			break
		}
	}

	switch {
	case path == "/" && method == "GET":
		getIndex(conn, db)
		break

	case path == "/script.js":
		getScript(conn, db)
		break

	case path == "/create" && method == "GET":
		getForm(conn)
		break
	
	case path == "/create" && method == "POST"

	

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
