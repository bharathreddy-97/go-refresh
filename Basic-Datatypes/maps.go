package datatypes

import (
	"fmt"
	"sync"
)

type ThreadSafeMap struct {
	m   map[string]int
	mut sync.Mutex
}

func MapExps() {
	m := map[string]int{}
	m["Bharath"] = 32
	m["Kaveri"] = 28

	// iterating maps
	for key, value := range m {
		fmt.Println("Key ", key, "Value ", value)
	}

	// maps are passed by reference by default
	anotherFunction(m)
	fmt.Println("Did it change ", m)

	// maps are thread safe if it only to read but not with writes. Using sync.Map works in this case or other alterative
	// is to create a another struct with map and sync.Mutex in it..
	safeMapOps()
	//unSafeMapOps() // This causes panic saying concurrent writes happened
}

func safeMapOps() {
	wg := sync.WaitGroup{}
	wg.Add(2)
	thSafeMap := ThreadSafeMap{}
	thSafeMap.m = map[string]int{}
	go funcAddingValuesSafely(&thSafeMap, "Test 1", &wg)
	go funcAddingValuesSafely(&thSafeMap, "Test 2", &wg)
	wg.Wait()

	fmt.Println(thSafeMap.m)
}

func unSafeMapOps() {
	wg := sync.WaitGroup{}
	wg.Add(2)
	normalMap := map[string]int{}

	go funcAddingValuesNotSafely(normalMap, "Test 1", &wg)
	go funcAddingValuesNotSafely(normalMap, "Test 2", &wg)
	wg.Wait()

	fmt.Println(normalMap)
}

func anotherFunction(m map[string]int) {
	m["Snigdha"] = 2
}

func funcAddingValuesNotSafely(m map[string]int, keyPrefix string, wg *sync.WaitGroup) {
	for i := 0; i < 100; i++ {
		key := fmt.Sprintf("%s Key %d", keyPrefix, i)
		m[key] = i
	}
	wg.Done()
}

func funcAddingValuesSafely(thSafe *ThreadSafeMap, keyPrefix string, wg *sync.WaitGroup) {
	for i := 0; i < 100; i++ {
		key := fmt.Sprintf("%s Key %d", keyPrefix, i)
		thSafe.mut.Lock()
		thSafe.m[key] = i
		thSafe.mut.Unlock()
	}
	wg.Done()
}
