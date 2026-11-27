package stringcompression

import (
	"bytes"
	"testing"
)

func TestCompress(t *testing.T) {
	tests := []struct {
		in   []byte
		want []byte
	}{
		{[]byte{'a', 'a', 'b', 'b', 'c', 'c', 'c'}, []byte{'a', '2', 'b', '2', 'c', '3'}},
		{[]byte{'a'}, []byte{'a'}},
		{[]byte{'a', 'b', 'b', 'b', 'b', 'b', 'b', 'b', 'b', 'b', 'b', 'b', 'b'}, []byte{'a', 'b', '1', '2'}},
	}
	for _, tt := range tests {
		buf := append([]byte(nil), tt.in...)
		n := Compress(buf)
		if !bytes.Equal(buf[:n], tt.want) {
			t.Fatalf("Compress(%q) = %q (len=%d), want %q", tt.in, buf[:n], n, tt.want)
		}
	}
}
