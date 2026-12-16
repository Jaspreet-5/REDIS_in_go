package store

// import (
// 	"fmt"
// 	"sync"
// 	"testing"
// )

// func TestStoreBasicOperations(t *testing.T) {
// 	db := New()

// 	// SET
// 	db.Set("name", "Jaspreet")

// 	// GET
// 	value, exists := db.Get("name")

// 	if !exists || value != "Jaspreet" {
// 		t.Fatal("GET failed")
// 	}

// 	// EXISTS
// 	if !db.Exists("name") {
// 		t.Fatal("EXISTS failed")
// 	}

// 	// DELETE
// 	if !db.Delete("name") {
// 		t.Fatal("DELETE failed")
// 	}

// 	// Verify deletion
// 	if db.Exists("name") {
// 		t.Fatal("Key still exists after deletion")
// 	}
// }

// func TestStoreConcurrentAccess(t *testing.T) {
// 	db := New()

// 	const totalGoroutines = 1000

// 	var wg sync.WaitGroup

// 	start := make(chan struct{})

// 	for i := 0; i < totalGoroutines; i++ {
// 		wg.Add(1)

// 		go func(id int) {
// 			defer wg.Done()

// 			<-start

// 			key := fmt.Sprintf("key-%d", id)
// 			value := fmt.Sprintf("value-%d", id)

// 			db.Set(key, value)

// 			got, exists := db.Get(key)

// 			if !exists || got != value {
// 				t.Errorf("GET failed for key %s", key)
// 				return
// 			}

// 			if !db.Exists(key) {
// 				t.Errorf("EXISTS failed for key %s", key)
// 				return
// 			}

// 			if !db.Delete(key) {
// 				t.Errorf("DELETE failed for key %s", key)
// 			}
// 		}(i)
// 	}

// 	close(start)

// 	wg.Wait()
// }
