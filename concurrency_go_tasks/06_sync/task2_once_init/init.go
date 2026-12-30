package initonce

import "sync"

var (
	once        sync.Once
	initialized bool
	mu sync.RWMutex
)

// Init выполняет однократную инициализацию ресурса.
func Init() {
	once.Do(func() {
		mu.Lock()
		initialized = true
		mu.Unlock()
	})
}

// Initialized возвращает, был ли инициализирован ресурс.
func Initialized() bool {
	mu.RLock()
	defer mu.RUnlock()
	
	return initialized
}
