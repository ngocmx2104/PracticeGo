# Hint 2 — LC 208 — Implement Trie (Prefix Tree)

Dùng `children [26]*trieNode` và `isEnd bool`. `Search` yêu cầu node cuối có `isEnd == true`, còn `StartsWith` chỉ cần đi hết được prefix mà không gặp `nil`.
