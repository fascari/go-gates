package sample

import (
	"database/sql"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLoan(t *testing.T) {
	_, _ = sql.Open("postgres", "")                      // want "untagged test reaches a database or the network"
	_, _ = http.Get("https://catalog.example.com/books") // want "untagged test reaches a database or the network"
	_, _ = net.Dial("tcp", "catalog.example.com:443")    // want "untagged test reaches a database or the network"

	srv := httptest.NewServer(http.NotFoundHandler())
	_, _ = http.Get(srv.URL)
	_, _ = srv.Client().Get(srv.URL + "/books")
	_, _ = http.Get("http://127.0.0.1:8080/books")
	_, _ = net.Dial("tcp", "localhost:8080")
}
