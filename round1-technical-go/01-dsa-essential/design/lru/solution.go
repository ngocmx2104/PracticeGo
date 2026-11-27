package lru

// LRU là cache dung lượng capacity.
// Get trả value hoặc -1 nếu miss. Get và Put đều tính là vừa dùng.
// Put key mới khi đầy thì evict key ít dùng nhất.
type LRU struct{}

func New(capacity int) *LRU {
	panic("implement me")
}

func (c *LRU) Get(key int) int {
	panic("implement me")
}

func (c *LRU) Put(key, value int) {
	panic("implement me")
}
