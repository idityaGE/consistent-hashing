package main

import (
	"fmt"
	"hash/fnv"
	"sort"
	"strconv"
)

type HashRing struct {
	nodes        []string
	ring         map[uint32]string
	sortedHashes []uint32
	replicas     int
}

func hashKey(key string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(key))
	return h.Sum32()
}

func NewHashRing(nodes []string, replicas int) HashRingI {
	hr := &HashRing{
		nodes:        []string{},
		ring:         make(map[uint32]string),
		sortedHashes: []uint32{},
		replicas:     replicas,
	}
	for _, n := range nodes {
		hr.AddNode(n)
	}
	return hr
}

func (hr *HashRing) AddNode(uri string) {
	for _, n := range hr.nodes {
		if n == uri {
			return
		}
	}
	hr.nodes = append(hr.nodes, uri)
	for i := 0; i < hr.replicas; i++ {
		h := hashKey(uri + "#" + strconv.Itoa(i))
		hr.ring[h] = uri
		idx := sort.Search(len(hr.sortedHashes), func(j int) bool { return hr.sortedHashes[j] >= h })
		hr.sortedHashes = append(hr.sortedHashes, 0)
		copy(hr.sortedHashes[idx+1:], hr.sortedHashes[idx:])
		hr.sortedHashes[idx] = h
	}
}

func (hr *HashRing) RemoveNode(uri string) {
	for i, n := range hr.nodes {
		if n == uri {
			hr.nodes = append(hr.nodes[:i], hr.nodes[i+1:]...)
			break
		}
	}
	for i := 0; i < hr.replicas; i++ {
		h := hashKey(uri + "#" + strconv.Itoa(i))
		delete(hr.ring, h)
		idx := sort.Search(len(hr.sortedHashes), func(j int) bool { return hr.sortedHashes[j] >= h })
		if idx < len(hr.sortedHashes) && hr.sortedHashes[idx] == h {
			hr.sortedHashes = append(hr.sortedHashes[:idx], hr.sortedHashes[idx+1:]...)
		}
	}
}

func (hr *HashRing) GetNode(key string) string {
	if len(hr.ring) == 0 {
		return ""
	}
	k := hashKey(key)
	idx := sort.Search(len(hr.sortedHashes), func(i int) bool { return hr.sortedHashes[i] >= k })
	if idx == len(hr.sortedHashes) {
		idx = 0
	}
	return hr.ring[hr.sortedHashes[idx]]
}

func (hr *HashRing) PrintRing() {
	for _, h := range hr.sortedHashes {
		fmt.Printf("Hash: %10d -> %s\n", h, hr.ring[h])
	}
}

func (hr *HashRing) PrintStats() {
	counts := make(map[string]int)
	for _, h := range hr.sortedHashes {
		counts[hr.ring[h]]++
	}
	fmt.Println("\n--- Virtual node count ---")
	for _, n := range hr.nodes {
		fmt.Printf("%s: %d\n", n, counts[n])
	}
}
