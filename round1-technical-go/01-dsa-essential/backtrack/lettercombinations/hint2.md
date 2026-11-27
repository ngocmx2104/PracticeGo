# Hint 2 — LC 17 — Letter Combinations of a Phone Number

Edge case: nếu `digits == ""` phải trả về slice rỗng `nil` (không phải `[]string{""}`). Dùng một `buf := make([]byte, len(digits))` ghi đè trực tiếp tại `buf[idx]` để không phải pop slice.
