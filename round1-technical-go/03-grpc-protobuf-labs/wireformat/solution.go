package wireformat

import "errors"

const (
	WireVarint          uint8 = 0 // int32, int64, uint32, uint64, sint32, sint64, bool, enum
	WireFixed64         uint8 = 1 // fixed64, sfixed64, double
	WireBytes           uint8 = 2 // string, bytes, embedded messages, packed repeated fields
	WireFixed32         uint8 = 5 // fixed32, sfixed32, float
	MaxFieldNumber            = (1 << 29) - 1
	ReservedRangeStart        = 19000
	ReservedRangeEnd          = 19999
)

var (
	ErrInvalidFieldNumber = errors.New("invalid or reserved protobuf field number")
	ErrInvalidWireType    = errors.New("invalid protobuf wire type")
	ErrTruncatedVarint    = errors.New("truncated varint buffer")
	ErrVarintOverflow     = errors.New("varint overflows 64-bit integer")
)

// EncodeVarint mã hóa số nguyên không dấu 64-bit theo chuẩn Base-128 Varint của Protobuf
// (little-endian 7-bit groups, MSB = 1 nếu còn byte tiếp theo, MSB = 0 ở byte cuối).
func EncodeVarint(v uint64) []byte {
	panic("implement me")
}

// DecodeVarint giải mã một giá trị uint64 từ đầu slice b.
// Trả về (giá trị, số byte đã đọc, lỗi).
// Trả ErrTruncatedVarint nếu hết buffer mà MSB vẫn bằng 1;
// trả ErrVarintOverflow nếu vượt quá 64-bit (quá 10 bytes hoặc byte thứ 10 > 1).
func DecodeVarint(b []byte) (uint64, int, error) {
	panic("implement me")
}

// EncodeZigZag ánh xạ số nguyên có dấu sang không dấu để số âm nhỏ tốn ít byte:
// 0 -> 0, -1 -> 1, 1 -> 2, -2 -> 3, 2 -> 4 ...
// Công thức chuẩn: (uint64(v) << 1) ^ uint64(v >> 63)
func EncodeZigZag(v int64) uint64 {
	panic("implement me")
}

// DecodeZigZag giải mã ngược từ uint64 về int64.
// Công thức chuẩn: int64((v >> 1) ^ uint64(-(int64(v & 1))))
func DecodeZigZag(v uint64) int64 {
	panic("implement me")
}

// EncodeTag tạo chuỗi byte Tag chuẩn Protobuf: key = (uint64(fieldNumber) << 3) | uint64(wireType).
// Yêu cầu kiểm tra hợp lệ:
// 1. fieldNumber phải nằm trong [1, MaxFieldNumber] và KHÔNG nằm trong dải bảo lưu nội bộ của
//    Protobuf [19000, 19999] -> nếu vi phạm trả ErrInvalidFieldNumber.
// 2. wireType chỉ chấp nhận WireVarint(0), WireFixed64(1), WireBytes(2), WireFixed32(5)
//    (bỏ qua group deprecated 3, 4) -> nếu vi phạm trả ErrInvalidWireType.
func EncodeTag(fieldNumber int, wireType uint8) ([]byte, error) {
	panic("implement me")
}
