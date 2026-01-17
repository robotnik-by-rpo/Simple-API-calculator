package main

import (
	"example/server"
	"fmt"
)

func main(){
	sample := server.NewHttpSample()
	serverMine := server.NewServer(sample)
	fmt.Println("Start server")
	if err := serverMine.StartServer(); err != nil{
		fmt.Println("Failed server")
	}
}