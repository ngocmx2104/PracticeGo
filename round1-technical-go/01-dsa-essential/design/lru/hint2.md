# Hint 2 — LC 146 — LRU Cache

Kết hợp `map[int]*node` với danh sách liên kết đôi có 2 sentinel node `head` và `tail` (tránh kiểm tra `nil` ở biên). (Mở rộng cho phỏng vấn Go: bọc `sync.RWMutex` / `sync.Mutex` để thread-safe).
