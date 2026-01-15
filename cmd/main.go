package main

import (
	"log"

	"go-chess/gateway"
	"go-chess/redisx"
)

func main() {

	client, err := redisx.NewClient()
	if err != nil {
		log.Fatal("Could not connect to redis!!!")
	}

	//store := store.NewStore(rdb)
	//gateway.WebsocketServer(store)
	websocketServer := gateway.NewServer("", client)
	websocketServer.Run()
}
