package main

import (
	"crypto/sha256"
	"time"
)

func main() {
	for {
		currentTimeBytes := []byte(time.Now().String())
		_ = sha256.Sum256(currentTimeBytes)
		time.Sleep(10 * time.Millisecond)
	}
}
