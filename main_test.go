package main

import "testing"

func TestProcessText(t *testing.T) {
    tests := []struct {
        name     string
        input    string
        expected string
    }{
        {"Hex", "1E (hex)", "30"},
        {"Bin", "10 (bin)", "2"},
        {"Up", "hello (up)", "HELLO"},
        {"Numbered Cap", "it was (cap, 2)", "It Was"},
        {"Punctuation", "hello ,world", "hello, world"},
        {"A to An", "a apple", "an apple"},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := ProcessText(tt.input)
            if got != tt.expected {
                t.Errorf("%s failed: got %q, want %q", tt.name, got, tt.expected)
            }
        })
    }
}
