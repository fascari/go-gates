package sample

import (
	"log"
	"os"
)

func Stop() {
	os.Exit(1) // want "exit outside package main"
}

func Fatal() {
	log.Fatal("x")        // want "exit outside package main"
	log.Fatalf("x %d", 1) // want "exit outside package main"
	log.Println("fine")
}
