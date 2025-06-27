package main

import (
	"log"

	"github.com/pieroshka/gordle/game"
)

func main() {
	if err := game.NewGame().InitLoop(); err != nil {
		log.Fatal(err)
	}
}
