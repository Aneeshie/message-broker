package main

import (
	"log"
	"net"

	commitlog "github.com/Aneeshie/message-broker/internal/commitLog"
	"github.com/Aneeshie/message-broker/internal/server"
)

func main() {
	ln, err := net.Listen("tcp", ":6969") 
	if err != nil {
		log.Fatal(err)
	}

	lg, err := commitlog.NewLog("./log.txt")
	if err != nil {
		log.Fatal(err)	
	}
	
	srv := server.NewServer(lg)

	if err := srv.Serve(ln); err != nil {
		log.Fatal(err)
	}
}


