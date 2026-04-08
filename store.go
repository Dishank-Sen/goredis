package main

type Store struct{
	Map map[string]string
}

func NewStore() *Store{
	return &Store{
		Map: make(map[string]string),
	}
}