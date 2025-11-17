package main

import (
	"io"
	"log"
	"net"
	"sync"
)

func forward(localPort, remoteAddr string) {
	listener, err := net.Listen("tcp", ":"+localPort)
	if err != nil {
		log.Fatalf("Failed to listen on %s: %v", localPort, err)
	}
	log.Printf("Forwarding localhost:%s → %s", localPort, remoteAddr)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Accept error on port %s: %v", localPort, err)
			continue
		}

		go func() {
			remote, err := net.Dial("tcp", remoteAddr)
			if err != nil {
				log.Printf("Dial error to %s: %v", remoteAddr, err)
				conn.Close()
				return
			}

			var wg sync.WaitGroup
			wg.Add(2)

			// local → remote
			go func() {
				defer wg.Done()
				io.Copy(remote, conn)
			}()

			// remote → local
			go func() {
				defer wg.Done()
				io.Copy(conn, remote)
			}()

			wg.Wait()
			conn.Close()
			remote.Close()
		}()
	}
}

func main() {
	targetIP := "192.168.1.36"

	go forward("3000", targetIP+":80")
	go forward("8889", targetIP+":8889")
	go forward("9997", targetIP+":9997")
	// go forward("3478", targetIP+":3478")

	select {} // keep alive
}
