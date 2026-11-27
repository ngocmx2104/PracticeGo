# Hint 3 (Golang Hints) — LC 2300 — Successful Pairs of Spells and Potions

Các thành phần Golang nên dùng:
- `slices.Sort(potions)`.
- `sort.Search(len(potions), func(j int) bool { return int64(s)*int64(potions[j]) >= success })` — cực ngắn gọn, không lo viết sai biên binary search!
