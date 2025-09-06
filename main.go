package main

import "github.com/bmqube/pigeon/server"

func main() {
	server := server.NewServer(":42069")
	server.Start()
}
