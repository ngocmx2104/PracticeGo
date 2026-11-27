# Hint 3 (Golang Hints) — LC 146 — LRU Cache

Các thành phần Golang nên dùng:
- Tự viết struct `node { key, val int; prev, next *node }` (hoặc dùng `container/list` của stdlib, nhưng tự viết node struct cho phỏng vấn sạch và không bị boxing `any`).
