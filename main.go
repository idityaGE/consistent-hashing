package main

import "fmt"

type HashRingI interface {
	GetNode(key string) string
	AddNode(uri string)
	RemoveNode(uri string)
	PrintRing()
	PrintStats()
}

func main() {
	nodes := []string{
		"192.168.0.246:11212",
		"192.168.0.247:11212",
		"192.168.0.248:11212",
		"192.168.0.249:11212",
		"192.168.0.250:11212",
		"192.168.0.251:11212",
		"192.168.0.252:11212",
	}

	ring := NewHashRing(nodes, 100)

	fmt.Println("Nodes:", nodes)
	fmt.Println("Key 'my-key' maps to:", ring.GetNode("my-key"))
	ring.PrintStats()
	fmt.Println("\n--- Ring layout (clockwise) ---")
	ring.PrintRing()
}
