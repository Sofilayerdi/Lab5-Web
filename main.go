package main

import (
	"bufio"
	"database/sql"
	"log"
	"net"
	"net/url"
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

	partsPath := strings.SplitN(path, "?", 2)

	var id string
	var page int = 1

	if len(partsPath) > 1 {
		params, _ := url.ParseQuery(partsPath[1])

		id = params.Get("id")

		pageStr := params.Get("page")
		if pageStr != "" {
			page, _ = strconv.Atoi(pageStr)
		}
	}

	route := partsPath[0]

	if len(partsPath) > 1 {
		params, _ := url.ParseQuery(partsPath[1])
		id = params.Get("id")
	}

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
	case route == "/" && method == "GET":
		getIndex(conn, db, page)

	case route == "/script.js":
		getScript(conn)

	case route == "/create" && method == "GET":
		getForm(conn)

	case route == "/create" && method == "POST":
		handleCreate(conn, reader, db, contentLength)

	case route == "/update" && method == "POST":
		handleUpdate(conn, db, id)

	case route == "/reduce" && method == "POST":
		handleReduce(conn, db, id)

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

func handleCreate(conn net.Conn, reader *bufio.Reader, db *sql.DB, contentLength int) {
	bodyBytes := make([]byte, contentLength)
	reader.Read(bodyBytes)

	body := string(bodyBytes)

	values, _ := url.ParseQuery(body)

	name := values.Get("series_name")
	current := values.Get("current_episode")
	total := values.Get("total_episodes")

	db.Exec(
		"INSERT INTO series (name, current_episode, total_episodes) VALUES (?, ?, ?)",
		name, current, total,
	)

	response := "HTTP/1.1 303 See Other\r\n" +
		"Location: /\r\n" +
		"Connection: close\r\n\r\n"

	conn.Write([]byte(response))
}

func handleUpdate(conn net.Conn, db *sql.DB, id string) {

	db.Exec(
		`UPDATE series
		SET current_episode = current_episode + 1
		 WHERE id = ? AND current_episode < total_episodes`,
		id,
	)

	response := "HTTP/1.1 200 OK\r\n" +
		"Content-Type: text/plain\r\n" +
		"Connection: close\r\n\r\n" +
		"ok"

	conn.Write([]byte(response))
}

func handleReduce(conn net.Conn, db *sql.DB, id string) {

	db.Exec(`
        UPDATE series
        SET current_episode = current_episode - 1
        WHERE id = ? AND current_episode > 1
    `, id)

	response := "HTTP/1.1 200 OK\r\n" +
		"Content-Type: text/plain\r\n" +
		"Connection: close\r\n\r\n" +
		"ok"

	conn.Write([]byte(response))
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
