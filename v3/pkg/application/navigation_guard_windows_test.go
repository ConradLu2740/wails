//go:build windows && !server

package application

import "testing"

func TestSameOriginTuple(t *testing.T) {
	tests := []struct {
		name     string
		expected string
		actual   string
		want     bool
	}{
		{name: "production", expected: "http://wails.localhost", actual: "http://wails.localhost/path", want: true},
		{name: "development", expected: "http://wails.localhost:9245", actual: "http://wails.localhost:9245/path", want: true},
		{name: "default port", expected: "http://wails.localhost:80", actual: "http://wails.localhost/path", want: true},
		{name: "other port", expected: "http://wails.localhost:9245", actual: "http://wails.localhost:9246/path", want: false},
		{name: "other host", expected: "http://wails.localhost:9245", actual: "http://127.0.0.1:9245/path", want: false},
		{name: "userinfo", expected: "http://wails.localhost:9245", actual: "http://user@wails.localhost:9245/path", want: false},
		{name: "scheme", expected: "http://wails.localhost:9245", actual: "https://wails.localhost:9245/path", want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := sameOriginTuple(test.expected, test.actual); got != test.want {
				t.Fatalf("sameOriginTuple(%q, %q) = %v, want %v", test.expected, test.actual, got, test.want)
			}
		})
	}
}
