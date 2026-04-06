package xsync

import (
	"sync"
	"testing"
)

func TestMapNewMap(t *testing.T) {
	m := NewMap[string, int]()
	if m == nil {
		t.Fatal("NewMap should return non-nil")
	}
	if m.Size() != 0 {
		t.Errorf("New map should be empty, got size %d", m.Size())
	}
}

func TestMapAddAndGet(t *testing.T) {
	m := NewMap[string, int]()

	m.Add("one", 1)
	m.Add("two", 2)

	val, ok := m.Get("one")
	if !ok {
		t.Error("Key 'one' should exist")
	}
	if val != 1 {
		t.Errorf("Expected value 1 for key 'one', got %d", val)
	}

	val, ok = m.Get("two")
	if !ok {
		t.Error("Key 'two' should exist")
	}
	if val != 2 {
		t.Errorf("Expected value 2 for key 'two', got %d", val)
	}

	_, ok = m.Get("three")
	if ok {
		t.Error("Key 'three' should not exist")
	}
}

func TestMapSwap(t *testing.T) {
	m := NewMap[string, int]()

	// First swap on empty key
	old, ok := m.Swap("key", 10)
	if ok {
		t.Error("Swap on non-existent key should return ok=false")
	}
	if old != 0 {
		t.Errorf("Swap on non-existent key should return zero value, got %d", old)
	}

	// Get should return new value
	val, ok := m.Get("key")
	if !ok || val != 10 {
		t.Errorf("After swap, Get should return 10, got %d (ok=%v)", val, ok)
	}

	// Second swap on existing key
	old, ok = m.Swap("key", 20)
	if !ok {
		t.Error("Swap on existing key should return ok=true")
	}
	if old != 10 {
		t.Errorf("Swap should return old value 10, got %d", old)
	}

	// Get should return new value
	val, ok = m.Get("key")
	if !ok || val != 20 {
		t.Errorf("After second swap, Get should return 20, got %d (ok=%v)", val, ok)
	}
}

func TestMapUpdate(t *testing.T) {
	m := NewMap[string, int]()

	// Update non-existent key
	m.Update("counter", func(v *int) {
		*v = 5
	})

	val, ok := m.Get("counter")
	if !ok || val != 5 {
		t.Errorf("Update should create key with value 5, got %d (ok=%v)", val, ok)
	}

	// Update existing key
	m.Update("counter", func(v *int) {
		*v += 10
	})

	val, ok = m.Get("counter")
	if !ok || val != 15 {
		t.Errorf("Update should modify value to 15, got %d (ok=%v)", val, ok)
	}
}

func TestMapEject(t *testing.T) {
	m := NewMap[string, int]()
	m.Add("key1", 100)
	m.Add("key2", 200)

	// Eject existing key
	val, ok := m.Eject("key1")
	if !ok {
		t.Error("Eject on existing key should return ok=true")
	}
	if val != 100 {
		t.Errorf("Eject should return value 100, got %d", val)
	}

	// Key should no longer exist
	_, ok = m.Get("key1")
	if ok {
		t.Error("After eject, key should not exist")
	}

	// Other key should still exist
	val, ok = m.Get("key2")
	if !ok || val != 200 {
		t.Errorf("Other key should still exist with value 200, got %d (ok=%v)", val, ok)
	}

	// Eject non-existent key
	val, ok = m.Eject("nonexistent")
	if ok {
		t.Error("Eject on non-existent key should return ok=false")
	}
	if val != 0 {
		t.Errorf("Eject on non-existent key should return zero value, got %d", val)
	}
}

func TestMapDelete(t *testing.T) {
	m := NewMap[string, int]()
	m.Add("key1", 100)
	m.Add("key2", 200)

	m.Delete("key1")

	_, ok := m.Get("key1")
	if ok {
		t.Error("After Delete, key should not exist")
	}

	// Delete non-existent key (should not panic)
	m.Delete("nonexistent")

	// Other key should still exist
	val, ok := m.Get("key2")
	if !ok || val != 200 {
		t.Errorf("Other key should still exist with value 200, got %d (ok=%v)", val, ok)
	}
}

func TestMapClear(t *testing.T) {
	m := NewMap[string, int]()
	m.Add("key1", 100)
	m.Add("key2", 200)
	m.Add("key3", 300)

	if m.Size() != 3 {
		t.Errorf("Expected size 3 before clear, got %d", m.Size())
	}

	m.Clear()

	if m.Size() != 0 {
		t.Errorf("Expected size 0 after clear, got %d", m.Size())
	}

	// Should be able to add after clear
	m.Add("newkey", 400)
	val, ok := m.Get("newkey")
	if !ok || val != 400 {
		t.Errorf("Should be able to add after clear, got %d (ok=%v)", val, ok)
	}
}

func TestMapSize(t *testing.T) {
	m := NewMap[string, int]()

	if m.Size() != 0 {
		t.Errorf("Empty map should have size 0, got %d", m.Size())
	}

	m.Add("key1", 1)
	if m.Size() != 1 {
		t.Errorf("Map should have size 1, got %d", m.Size())
	}

	m.Add("key2", 2)
	if m.Size() != 2 {
		t.Errorf("Map should have size 2, got %d", m.Size())
	}

	m.Delete("key1")
	if m.Size() != 1 {
		t.Errorf("After delete, map should have size 1, got %d", m.Size())
	}

	m.Clear()
	if m.Size() != 0 {
		t.Errorf("After clear, map should have size 0, got %d", m.Size())
	}
}

func TestMapModify(t *testing.T) {
	m := NewMap[string, int]()
	m.Add("a", 1)
	m.Add("b", 2)

	m.Modify(func(mp map[string]int) {
		mp["c"] = 3
		delete(mp, "a")
		mp["b"] = 20
	})

	if m.Size() != 2 {
		t.Errorf("Expected size 2 after modify, got %d", m.Size())
	}

	val, ok := m.Get("a")
	if ok {
		t.Error("Key 'a' should have been deleted")
	}

	val, ok = m.Get("b")
	if !ok || val != 20 {
		t.Errorf("Key 'b' should have value 20, got %d (ok=%v)", val, ok)
	}

	val, ok = m.Get("c")
	if !ok || val != 3 {
		t.Errorf("Key 'c' should have value 3, got %d (ok=%v)", val, ok)
	}
}

func TestMapRead(t *testing.T) {
	m := NewMap[string, int]()
	m.Add("a", 1)
	m.Add("b", 2)

	var results []int
	m.Read(func(get func(string) (int, bool)) {
		for _, key := range []string{"a", "b", "c"} {
			if val, ok := get(key); ok {
				results = append(results, val)
			}
		}
	})

	if len(results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(results))
	}

	// Results could be in any order, so check both
	found1, found2 := false, false
	for _, val := range results {
		if val == 1 {
			found1 = true
		}
		if val == 2 {
			found2 = true
		}
	}
	if !found1 || !found2 {
		t.Errorf("Expected to find values 1 and 2, got %v", results)
	}
}

func TestMapRange(t *testing.T) {
	m := NewMap[string, int]()
	m.Add("a", 1)
	m.Add("b", 2)
	m.Add("c", 3)

	visited := make(map[string]int)
	m.Range(func(k string, v int) bool {
		visited[k] = v
		return true
	})

	if len(visited) != 3 {
		t.Errorf("Range should visit all 3 elements, visited %d", len(visited))
	}

	for k, v := range map[string]int{"a": 1, "b": 2, "c": 3} {
		if visited[k] != v {
			t.Errorf("Key %s should have value %d, got %d", k, v, visited[k])
		}
	}
}

func TestMapRangeEarlyExit(t *testing.T) {
	m := NewMap[string, int]()
	for i := 0; i < 10; i++ {
		m.Add(string(rune('a'+i)), i)
	}

	count := 0
	m.Range(func(k string, v int) bool {
		count++
		return count < 3 // Stop after 3 iterations
	})

	if count != 3 {
		t.Errorf("Range should stop after 3 iterations, got %d", count)
	}
}

func TestMapForEach(t *testing.T) {
	m := NewMap[string, int]()
	m.Add("a", 1)
	m.Add("b", 2)
	m.Add("c", 3)

	sum := 0
	m.ForEach(func(k string, v int) {
		sum += v
	})

	if sum != 6 {
		t.Errorf("ForEach should sum all values to 6, got %d", sum)
	}
}

func TestMapConcurrentAccess(t *testing.T) {
	m := NewMap[int, int]()
	var wg sync.WaitGroup

	// Concurrent writes
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			m.Add(idx, idx*10)
		}(i)
	}
	wg.Wait()

	if m.Size() != 100 {
		t.Errorf("Expected 100 elements after concurrent writes, got %d", m.Size())
	}

	// Concurrent read-write
	for i := 0; i < 50; i++ {
		wg.Add(2)
		go func(idx int) {
			defer wg.Done()
			m.Get(idx)
		}(i)
		go func(idx int) {
			defer wg.Done()
			m.Delete(idx)
		}(i)
	}
	wg.Wait()

	// Concurrent reads
	total := 0
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			m.Size()
		}()
	}
	wg.Wait()

	_ = total // Use total to avoid compiler warning
}

func TestMapGenericTypes(t *testing.T) {
	// Test with different types
	m1 := NewMap[int, string]()
	m1.Add(1, "one")
	val, ok := m1.Get(1)
	if !ok || val != "one" {
		t.Errorf("Int->String map failed: got %q (ok=%v)", val, ok)
	}

	m2 := NewMap[float64, bool]()
	m2.Add(3.14, true)
	val2, ok := m2.Get(3.14)
	if !ok || !val2 {
		t.Errorf("Float64->Bool map failed: got %v (ok=%v)", val2, ok)
	}

	type Person struct {
		Name string
		Age  int
	}
	m3 := NewMap[string, Person]()
	m3.Add("john", Person{"John", 30})
	val3, ok := m3.Get("john")
	if !ok || val3.Name != "John" || val3.Age != 30 {
		t.Errorf("String->Struct map failed: got %v (ok=%v)", val3, ok)
	}
}
