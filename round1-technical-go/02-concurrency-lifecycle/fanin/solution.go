package fanin

import "context"

// Merge gộp nhiều channel vào một channel.
// Đóng output khi mọi input đã đóng, hoặc khi ctx done.
// Không leak goroutine sau khi hàm trả về và output được drain hoặc ctx cancel.
func Merge(ctx context.Context, ins ...<-chan int) <-chan int {
	panic("implement me")
}
