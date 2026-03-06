package main

import (
	"database/sql"
	"fmt"
	"net"

	_ "modernc.org/sqlite"
)

func getIndex(conn net.Conn, db *sql.DB, page int) {

	var data string
	var id int
	var name string
	var current int
	var total int

	limit := 5
	offset := (page - 1) * limit
	cursor, _ := db.Query("SELECT * FROM series LIMIT ? OFFSET ?", limit, offset)

	for cursor.Next() {
		cursor.Scan(&id, &name, &current, &total)
		data += fmt.Sprintf(`<tr><td>%d</td><td>%s</td><td>%d</td><td>%d</td><td><button onclick="nextEpisode(%d)">+1</button> <button onclick="prevEpisode(%d)">-1</button></td></tr>`, id, name, current, total, id, id)
	}

	body := fmt.Sprintf(`<html><style>header{text-align: center; padding: 7px; text-decoration: underline;} table{margin: 0 auto;} th{background-color: #E37383; color: white; padding: 10px;} td {border-bottom:1px solid black;border-color: pink;} td {padding: 10px;} button {justify-content: center; margin: 0 auto} .pag{text-align:center; margin-top:20px;}</style><body><header><h1>My Series Tracker</h1></header><table><tr><th>#</th><th>Name</th><th>Current Episode</th><th>Total Episodes</th><th>Actualizar</th></tr>%s</table><div class="pag"><a href="/?page=%d">Prev</a> |<a href="/?page=%d">Next</a></div><br><form action="/create" method="GET" style="text-align:center;"><button type="submit">Crear nueva serie</button></form> <script src="/script.js"></script> </body></html>`, data, page-1, page+1)

	contentLength := len([]byte(body))

	response := fmt.Sprintf(
		"HTTP/1.1 200 OK\r\n"+
			"Content-Type: text/html\r\n"+
			"Content-Length: %d\r\n"+
			"Connection: close\r\n"+
			"\r\n"+
			"%s", contentLength, body)

	conn.Write([]byte(response))
}
