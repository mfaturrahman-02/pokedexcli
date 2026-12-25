package pokecache

import (
	"testing"
	"time"
)

func TestAddGet(t *testing.T) {
	const interval = 5 * time.Second
	cache := NewCache(interval)

	// 1. Skenario Add & Get
	key1 := "https://example.com"
	expected1 := []byte("testdata")
	cache.Add(key1, expected1)

	val, ok := cache.Get(key1)
	if !ok {
		t.Errorf("expected to find key %s", key1)
		return
	}
	if string(val) != string(expected1) {
		t.Errorf("expected value %q, got %q", expected1, val)
	}

	// 2. Skenario Multiple Keys (tidak saling menimpa)
	key2 := "https://example.com/path"
	expected2 := []byte("moretestdata")
	cache.Add(key2, expected2)

	val1, ok := cache.Get(key1)
	if !ok {
		t.Errorf("expected to still find key %s", key1)
		return
	}
	if string(val1) != string(expected1) {
		t.Errorf("expected key1 value %q, got %q", expected1, val1)
	}

	val2, ok := cache.Get(key2)
	if !ok {
		t.Errorf("expected to find key %s", key2)
		return
	}
	if string(val2) != string(expected2) {
		t.Errorf("expected key2 value %q, got %q", expected2, val2)
	}

	// 3. Skenario Replace (menimpa nilai key yang sudah ada)
	updated1 := []byte("newdata")
	cache.Add(key1, updated1)

	val, ok = cache.Get(key1)
	if !ok {
		t.Errorf("expected to find key %s after replace", key1)
		return
	}
	if string(val) != string(updated1) {
		t.Errorf("expected updated value %q, got %q", updated1, val)
	}

	// 4. Skenario Missing Key (key tidak ada)
	missingKey := "https://not-found.com"
	val, ok = cache.Get(missingKey)
	if ok {
		t.Errorf("expected key %s not to be found", missingKey)
	}
	if val != nil {
		t.Errorf("expected nil value for missing key, got %q", val)
	}
}

func TestReapLoop(t *testing.T) {
	const baseTime = 5 * time.Millisecond
	const waitTime = baseTime + 5*time.Millisecond
	cache := NewCache(baseTime)

	cache.Add("https://example.com", []byte("testdata"))

	// Cek segera: entry baru harus masih ada
	_, ok := cache.Get("https://example.com")
	if !ok {
		t.Errorf("expected to find key")
		return
	}

	// Tunggu melewati interval + waktu ekstra untuk tick berikutnya
	time.Sleep(waitTime)

	// Cek lagi: entry lama harus sudah dihapus oleh reapLoop
	_, ok = cache.Get("https://example.com")
	if ok {
		t.Errorf("expected to not find key")
		return
	}
}
