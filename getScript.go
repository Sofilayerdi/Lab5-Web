package main

import (
	"database/sql"
	"fmt"
	"net"

	_ "modernc.org/sqlite"
)

func getScript(conn net.Conn, db *sql.DB) {

	body := "console.log('Hola desde el script archivo');"
	// <script src = >  path = './index.js'</script>
	contentLength := len([]byte(body))

	response := fmt.Sprintf(
		"HTTP/1.1 200 OK\r\n"+
			"Content-Type: application/javascript\r\n"+
			"Content-Length: %d\r\n"+
			"Connection: close\r\n"+
			"\r\n"+
			"%s", contentLength, body)

	conn.Write([]byte(response))
}
