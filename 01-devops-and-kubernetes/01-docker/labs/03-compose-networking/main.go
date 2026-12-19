package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

func increment(addr string) (int64, error) {
	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		return 0, err
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
		return 0, err
	}
	// RESP: array of two bulk strings, INCR and hits.
	if _, err := fmt.Fprint(conn, "*2\r\n$4\r\nINCR\r\n$4\r\nhits\r\n"); err != nil {
		return 0, err
	}
	line, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		return 0, err
	}
	if !strings.HasPrefix(line, ":") {
		return 0, fmt.Errorf("unexpected Redis response")
	}
	return strconv.ParseInt(strings.TrimSpace(line[1:]), 10, 64)
}

func main() {
	cache := os.Getenv("CACHE_ADDR")
	if cache == "" {
		cache = "cache:6379"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "hello from the multi-tier API")
	})
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})
	mux.HandleFunc("POST /hits", func(w http.ResponseWriter, r *http.Request) {
		count, err := increment(cache)
		if err != nil {
			log.Printf("cache increment failed: %v", err)
			http.Error(w, "cache unavailable", http.StatusServiceUnavailable)
			return
		}
		fmt.Fprintln(w, count)
	})
	server := &http.Server{
		Addr: ":8080",
		Handler: mux,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout: 6 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
