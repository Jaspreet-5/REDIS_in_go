package main

import (
	"REDIS/internal/store"
	"fmt"
	"sync"
)

func main() {

	db := store.New(5)
	var wg sync.WaitGroup

	wg.Add(2)

	go func() {
		defer wg.Done()
		db.Set("name", "Jaspreet")
	}()

	go func() {
		defer wg.Done()
		db.Set("language", "Golang")
	}()

	wg.Wait()

	// GET
	value, exists := db.Get("name")
	fmt.Println("GET:", value, exists)

	// EXISTS
	fmt.Println("EXISTS:", db.Exists("language"))

	// DELETE
	fmt.Println("DEL:", db.Delete("name"))

	// Verify deletion
	value, exists = db.Get("name")
	fmt.Println("GET after deletion:", value, exists)
}
