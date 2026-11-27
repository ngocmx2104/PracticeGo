package wireformat

import (
	"bytes"
	"errors"
	"math"
	"testing"
)

func TestVarintRoundTrip(t *testing.T) {
	tests := []struct {
		name     string
		val      uint64
		wantByte []byte
	}{
		{name: "zero", val: 0, wantByte: []byte{0x00}},
		{name: "one", val: 1, wantByte: []byte{0x01}},
		{name: "max single byte 127", val: 127, wantByte: []byte{0x7f}},
		{name: "min two bytes 128", val: 128, wantByte: []byte{0x80, 0x01}},
		{name: "protobuf docs classic 150", val: 150, wantByte: []byte{0x96, 0x01}},
		{name: "negative one two's complement varint (10 bytes!)", val: ^uint64(0), wantByte: []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01}},
		{name: "max uint64", val: math.MaxUint64, wantByte: []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := EncodeVarint(tt.val)
			if !bytes.Equal(got, tt.wantByte) {
				t.Fatalf("EncodeVarint(%d) = %x, want %x", tt.val, got, tt.wantByte)
			}
			decoded, n, err := DecodeVarint(got)
			if err != nil {
				t.Fatalf("DecodeVarint(%x) unexpected error: %v", got, err)
			}
			if n != len(got) || decoded != tt.val {
				t.Fatalf("DecodeVarint(%x) = (%d, %d), want (%d, %d)", got, decoded, n, tt.val, len(got))
			}
		})
	}
}

func TestDecodeVarintErrors(t *testing.T) {
	if _, _, err := DecodeVarint(nil); !errors.Is(err, ErrTruncatedVarint) {
		t.Fatalf("empty buffer: got %v, want ErrTruncatedVarint", err)
	}
	if _, _, err := DecodeVarint([]byte{0x80}); !errors.Is(err, ErrTruncatedVarint) {
		t.Fatalf("unfinished continuation bit: got %v, want ErrTruncatedVarint", err)
	}
	overflow := []byte{0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x02}
	if _, _, err := DecodeVarint(overflow); !errors.Is(err, ErrVarintOverflow) {
		t.Fatalf("overflow 10th byte: got %v, want ErrVarintOverflow", err)
	}
}

func TestZigZagRoundTrip(t *testing.T) {
	cases := []struct {
		in   int64
		want uint64
	}{
		{0, 0},
		{-1, 1},
		{1, 2},
		{-2, 3},
		{2147483647, 4294967294},
		{-2147483648, 4294967295},
		{math.MaxInt64, math.MaxUint64 - 1},
		{math.MinInt64, math.MaxUint64},
	}
	for _, tc := range cases {
		enc := EncodeZigZag(tc.in)
		if enc != tc.want {
			t.Fatalf("EncodeZigZag(%d) = %d, want %d", tc.in, enc, tc.want)
		}
		// Chứng minh sint64 mã hóa -1 chỉ tốn đúng 1 byte thay vì 10 bytes!
		if tc.in == -1 && len(EncodeVarint(enc)) != 1 {
			t.Fatalf("expected ZigZag(-1) varint to take 1 byte, got %d", len(EncodeVarint(enc)))
		}
		if dec := DecodeZigZag(enc); dec != tc.in {
			t.Fatalf("DecodeZigZag(%d) = %d, want %d", enc, dec, tc.in)
		}
	}
}

func TestEncodeTag(t *testing.T) {
	// Field 1..15 chỉ tốn 1 byte tag!
	tag1, err := EncodeTag(1, WireVarint)
	if err != nil || len(tag1) != 1 || tag1[0] != 0x08 {
		t.Fatalf("EncodeTag(1, WireVarint) = (%x, %v), want (08, nil)", tag1, err)
	}
	tag15, err := EncodeTag(15, WireBytes)
	if err != nil || len(tag15) != 1 {
		t.Fatalf("EncodeTag(15, WireBytes) expected 1-byte tag, got (%x, %v)", tag15, err)
	}
	// Field 16 bắt đầu tốn 2 bytes tag!
	tag16, err := EncodeTag(16, WireVarint)
	if err != nil || len(tag16) != 2 {
		t.Fatalf("EncodeTag(16, WireVarint) expected 2-byte tag, got (%x, %v)", tag16, err)
	}

	// Kiểm tra bắt lỗi dải reserved 19000..19999 và biên không hợp lệ
	for _, badField := range []int{0, -5, 19000, 19500, 19999, MaxFieldNumber + 1} {
		if _, err := EncodeTag(badField, WireVarint); !errors.Is(err, ErrInvalidFieldNumber) {
			t.Fatalf("field %d: got err %v, want ErrInvalidFieldNumber", badField, err)
		}
	}
	if _, err := EncodeTag(1, 3); !errors.Is(err, ErrInvalidWireType) {
		t.Fatalf("wireType 3: got err %v, want ErrInvalidWireType", err)
	}
}
