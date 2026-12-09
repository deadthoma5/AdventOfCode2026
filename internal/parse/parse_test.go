package parse

import (
	"reflect"
	"testing"
)

func TestLines(t *testing.T) {
	tests := []struct {
		name, in string
		want     []string
	}{
		{"empty", "", nil},
		{"only newlines", "\n\n", nil},
		{"single", "a", []string{"a"}},
		{"trailing newline", "a\nb\n", []string{"a", "b"}},
		{"crlf", "a\r\nb\r\n", []string{"a", "b"}},
		{"keeps inner blank", "a\n\nb", []string{"a", "", "b"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Lines(tc.in); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Lines(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestBlocks(t *testing.T) {
	tests := []struct {
		name, in string
		want     [][]string
	}{
		{"empty", "", nil},
		{"only newlines", "\n\n\n", nil},
		{"one block", "a\nb\nc", [][]string{{"a", "b", "c"}}},
		{"one block trailing newline", "a\nb\n", [][]string{{"a", "b"}}},
		{"two blocks", "a\nb\n\nc", [][]string{{"a", "b"}, {"c"}}},
		{"extra blank lines", "\n\na\n\n\n\nb\n\n\n", [][]string{{"a"}, {"b"}}},
		{"crlf", "a\r\n\r\nb\r\n", [][]string{{"a"}, {"b"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Blocks(tc.in); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Blocks(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestFields(t *testing.T) {
	tests := []struct {
		name, in string
		want     [][]string
	}{
		{"empty", "", nil},
		{"one line", "[9] [*9] [/2]", [][]string{{"[9]", "[*9]", "[/2]"}}},
		{"extra spaces", "  a   b\t c \n", [][]string{{"a", "b", "c"}}},
		{"multi line", "a b\nc\n", [][]string{{"a", "b"}, {"c"}}},
		{"inner blank", "a\n\nb", [][]string{{"a"}, {}, {"b"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Fields(tc.in); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Fields(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestKeyValues(t *testing.T) {
	tests := []struct {
		name, in string
		want     map[string]string
		wantErr  bool
	}{
		{"empty", "", map[string]string{}, false},
		{"day08 sample", "Seed: abcde\nPassword start: 60\nPassword length: 8\n",
			map[string]string{"Seed": "abcde", "Password start": "60", "Password length": "8"}, false},
		{"first colon only", "Time: 12:30", map[string]string{"Time": "12:30"}, false},
		{"empty value", "a:", map[string]string{"a": ""}, false},
		{"crlf and blank lines", "a: 1\r\n\r\nb: 2\r\n", map[string]string{"a": "1", "b": "2"}, false},
		{"no colon", "a 1", nil, true},
		{"empty key", ": 1", nil, true},
		{"duplicate key", "a: 1\na: 2", nil, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := KeyValues(tc.in)
			if (err != nil) != tc.wantErr {
				t.Fatalf("KeyValues(%q) error = %v, wantErr %v", tc.in, err, tc.wantErr)
			}
			if !tc.wantErr && !reflect.DeepEqual(got, tc.want) {
				t.Errorf("KeyValues(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
