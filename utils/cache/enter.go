package cache

import (
	"bufio"
	"os"
	"sync"
)

type CacheMap struct {
	mu    sync.RWMutex
	cache map[string]struct{}
	path  string
}

func (ca *CacheMap) InitCache(path string) error {
	cache := make(map[string]struct{})
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			file, err = os.Create(path)
			ca.cache = cache
			ca.path = path
			return nil
		}
		return err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		id := scanner.Text()
		if id != "" {
			cache[id] = struct{}{}
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	ca.cache = cache
	ca.path = path
	return nil
}
func (ca *CacheMap) WriteCache(orderID string) error {
	ca.mu.Lock()
	defer ca.mu.Unlock()
	if _, exists := ca.cache[orderID]; exists {
		return nil
	}
	ca.cache[orderID] = struct{}{}
	f, err := os.OpenFile(ca.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(orderID + "\n")
	return err
}

func (ca *CacheMap) ReadCache(orderID string) bool {
	ca.mu.RLock()
	defer ca.mu.RUnlock()
	_, exists := ca.cache[orderID]
	return exists
}
