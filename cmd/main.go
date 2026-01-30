package main

import (
	"log"

	"go-chess/game"
	"go-chess/gateway"
	"go-chess/redisx"
	"go-chess/store"
)

func main() {

	client, err := redisx.NewClient()
	if err != nil {
		log.Fatal("Could not connect to redis!!!")
	}

	store := store.NewRedisStore(client)
	router := game.NewRouterInMem(store)
	//gateway.WebsocketServer(store)
	websocketServer := gateway.NewServer("", client, router)
	websocketServer.Run()
}
