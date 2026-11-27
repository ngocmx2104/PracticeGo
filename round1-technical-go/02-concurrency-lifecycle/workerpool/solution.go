package workerpool

import "context"

// Run chạy fn cho từng job bằng n worker.
// Kết quả cùng thứ tự với jobs (index i ↔ jobs[i]).
// ctx bị cancel thì trả ctx.Err() và không leak goroutine.
// fn trả error thì dừng, trả error đó (ctx ưu tiên nếu cả hai).
func Run(ctx context.Context, n int, jobs []int, fn func(context.Context, int) (int, error)) ([]int, error) {
	panic("implement me")
}
