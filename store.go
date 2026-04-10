package main

import "sync"

type Store struct{
	Map map[string]string
	mu sync.RWMutex
}

func NewStore() *Store{
	return &Store{
		Map: make(map[string]string),
	}
}