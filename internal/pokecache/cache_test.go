package pokecache

import (
	"bytes"
	"testing"
	"time"
)

func TestCache(t *testing.T) {
	type pair struct {
		key string
		val []byte
	}
	
	cases := []struct {
		name        string
		adds        []pair // Add() calls, in order
		getKey      string // key passed to Get() afterward
		expectedVal []byte
		expectedOk  bool
		expectedLen int // expected len(c.entries) after all adds
		sleep		bool //used for testing reaping
	}{
		{
			name:        "get from empty cache",
			adds:        nil,
			getKey:      "missing",
			expectedVal: nil,
			expectedOk:  false,
			expectedLen: 0,
		},
		{
			name:        "get existing key returns data",
			adds:        []pair{{"a", []byte("hello")}},
			getKey:      "a",
			expectedVal: []byte("hello"),
			expectedOk:  true,
			expectedLen: 1,
		},
		{
			name:        "missing key in non-empty cache",
			adds:        []pair{{"a", []byte("hello")}},
			getKey:      "b",
			expectedVal: nil,
			expectedOk:  false,
			expectedLen: 1,
		},
		{
			name: "same key overwrites first insertion",
			adds: []pair{
				{"a", []byte("first")},
				{"a", []byte("second")},
			},
			getKey:      "a",
			expectedVal: []byte("second"),
			expectedOk:  true,
			expectedLen: 1, // overwrite must not create a second entry
		},
		{
			name: "multiple keys, retrieve first",
			adds: []pair{
				{"a", []byte("one")},
				{"b", []byte("two")},
				{"c", []byte("three")},
			},
			getKey:      "a",
			expectedVal: []byte("one"),
			expectedOk:  true,
			expectedLen: 3,
		},
		{
			name: "multiple keys, retrieve last",
			adds: []pair{
				{"a", []byte("one")},
				{"b", []byte("two")},
				{"c", []byte("three")},
			},
			getKey:      "c",
			expectedVal: []byte("three"),
			expectedOk:  true,
			expectedLen: 3,
		},
		{
			name: "overwriting one key leaves others untouched",
			adds: []pair{
				{"a", []byte("one")},
				{"b", []byte("two")},
				{"a", []byte("changed")},
			},
			getKey:      "b",
			expectedVal: []byte("two"),
			expectedOk:  true,
			expectedLen: 2,
		},
		{
			name:        "keys are case sensitive",
			adds:        []pair{{"Key", []byte("value")}},
			getKey:      "key",
			expectedVal: nil,
			expectedOk:  false,
			expectedLen: 1,
		},
		{
			name:        "empty string is a valid key",
			adds:        []pair{{"", []byte("empty-key")}},
			getKey:      "",
			expectedVal: []byte("empty-key"),
			expectedOk:  true,
			expectedLen: 1,
		},
		{
			name:        "empty value is stored, not treated as missing",
			adds:        []pair{{"a", []byte{}}},
			getKey:      "a",
			expectedVal: []byte{},
			expectedOk:  true, // ok must be true even though there's no data
			expectedLen: 1,
		},
		{
			name:        "nil value is stored, not treated as missing",
			adds:        []pair{{"a", nil}},
			getKey:      "a",
			expectedVal: nil,
			expectedOk:  true,
			expectedLen: 1,
		},
		{
			name:        "binary data with zero bytes",
			adds:        []pair{{"bin", []byte{0x00, 0xFF, 0x00, 0x10}}},
			getKey:      "bin",
			expectedVal: []byte{0x00, 0xFF, 0x00, 0x10},
			expectedOk:  true,
			expectedLen: 1,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			cacheDuration := 50 * time.Second
			c := NewCache(cacheDuration)

			for _, add := range testCase.adds {
				c.Add(add.key, add.val)
			}

			gotVal, gotOk := c.Get(testCase.getKey)
			gotLen := len(c.entries)

			if !bytes.Equal(gotVal, testCase.expectedVal) {
				t.Errorf("Get(%q) value = %q, want %q", testCase.getKey, gotVal, testCase.expectedVal)
			}
			if gotOk != testCase.expectedOk {
				t.Errorf("Get(%q) ok = %t, want %t", testCase.getKey, gotOk, testCase.expectedOk)
			}
			if gotLen != testCase.expectedLen {
				t.Errorf("len(entries) = %d, want %d", gotLen, testCase.expectedLen)
			}
		})
	}
}

func TestReapLoop(t *testing.T) {
	t.Run("Reap Loop", func(t *testing.T){
		cacheDuration := 50 * time.Millisecond
		c := NewCache(cacheDuration)
		c.Add("test", []byte("test"))
		_, present := c.Get("test")
		if !present {
			t.Errorf("Entry reaped before duration")
		}
		time.Sleep(cacheDuration * 3)
		_, present = c.Get("test")
		if present {
			t.Errorf("Entry not reaped")
		}
	})
}