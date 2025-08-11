package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"sync"
)

var (
	listenAddr = "localhost:8080"
	server     = []string{
		"localhost:5001",
		"localhost:5002",
		"localhost:5003",
	}
	counter int
	mu      sync.Mutex // counter değişkenini güvenli güncellemek için
)

func main() {
	listener, err := net.Listen("tcp", listenAddr)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	defer listener.Close()
	log.Printf("Load balancer listening on %s", listenAddr)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("failed to accept connection: %v", err)
			continue
		}

		backend := chooseBackend()
		log.Printf("New connection routed to %s", backend)

		go func() {
			if err := proxy(backend, conn); err != nil {
				log.Printf("proxy error: %v", err)
			}
		}()
	}
}

func proxy(backend string, c net.Conn) error {
	bc, err := net.Dial("tcp", backend)
	if err != nil {
		return fmt.Errorf("failed to connect to backend: %s, %v", backend, err)
	}
	defer bc.Close()
	defer c.Close()

	go io.Copy(bc, c)
	go io.Copy(c, bc)
	return nil
}

func chooseBackend() string {
	mu.Lock()
	defer mu.Unlock()
	backend := server[counter%len(server)]
	counter++
	return backend
}
