//go:build ignore

package main

import (
"log"
"github.com/alicebob/miniredis/v2"
)

func main() {
s, err := miniredis.Run()
if err != nil {
log.Fatal(err)
}
defer s.Close()

// Restart on fixed port 6379
s.Close()
s = miniredis.NewMiniRedis()
if err := s.StartAddr("localhost:6379"); err != nil {
log.Fatal(err)
}
log.Println("Redis server running on localhost:6379")
select {}
}
