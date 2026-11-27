# 01 — DSA Essential: Trọn Bộ LeetCode 75 (+11 Bài Bonus Thực Chiến)

Thư mục này chứa đủ **75/75 bài chính thức của lộ trình LeetCode 75** chia theo đúng **22 nhóm pattern**, đồng thời **giữ nguyên 100% 11 bài kinh điển cũ** (`twosum` đã giải, `lru`, `longestsubstr`, `parentheses`, `rotated`, `islands`, `topk`, `maxsubarray`, `levelorder`, `coinchange`, `subsets`).

> **Hệ thống Hint 3 cấp độ tách riêng từng file (Chống spoil khi đang nghĩ):**
> Trong mỗi thư mục bài tập đều có sẵn 3 file tách biệt để bạn mở theo từng nấc khi bí:
> - `hint1.md`: Định hướng tư duy (Intuition), không lộ thuật toán.
> - `hint2.md`: Hướng tiếp cận thuật toán, edge case & độ phức tạp mục tiêu.
> - `hint3.md`: Các hàm/package chuẩn của **Golang** (`container/heap`, `slices`, `strings.Builder`, `sort.Search`...) giúp bạn viết code idiomatic Go.

> **Chiến lược phân bổ thời gian khôn ngoan cho vị trí Senior Golang tại ANDPAD:**
> Vì **gRPC/Protobuf, Go Concurrency/Lifecycle và Project Round 2** mới là yếu tố quyết định đậu/trượt, đừng cày tuần tự từ bài 1 đến bài 75! Hãy đi theo **Thứ tự Ưu tiên ROI (P0 -> P1 -> P2)** bên dưới: chỉ cần nắm chắc **24 bài P0** là bạn đã bao phủ đủ toàn bộ 22 pattern cho vòng Live Coding.

```bash
# Chạy kiểm thử cho 1 bài bất kỳ (ví dụ Koko Eating Bananas - LC 875):
make one PKG=./round1-technical-go/01-dsa-essential/binarysearch/kokobananas
```

---

## Bảng Tổng Hợp 75 Bài LeetCode 75 Theo 22 Chủ Đề

### 1. Array / String (9 bài)
| Mức ưu tiên | LC # | Package | Hàm cần viết | Pattern cốt lõi |
| :---: | :---: | :--- | :--- | :--- |
| **P0** | 238 | `arrays/productexceptself` | `ProductExceptSelf` | Prefix & Suffix product O(1) extra space |
| **P0** | 443 | `arrays/stringcompression` | `Compress` | Read/Write two pointers in-place |
| **P1** | 151 | `arrays/reversewords` | `ReverseWords` | Chuẩn hóa khoảng trắng & đảo từ |
| **P1** | 334 | `arrays/increasingtriplet` | `IncreasingTriplet` | Greedy 2 ngưỡng `first`, `second` |
| P2 | 1768 | `arrays/mergestrings` | `MergeAlternately` | Two pointers cơ bản |
| P2 | 1071 | `arrays/gcdofstrings` | `GcdOfStrings` | Kiểm tra `s1+s2 == s2+s1` + GCD độ dài |
| P2 | 1431 | `arrays/kidscandies` | `KidsWithCandies` | Tìm max mảng |
| P2 | 605 | `arrays/canplaceflowers` | `CanPlaceFlowers` | Greedy kiểm tra biên trái/phải |
| P2 | 345 | `arrays/reversevowels` | `ReverseVowels` | Two pointers đầu-cuối |

### 2. Two Pointers (4 bài)
| Mức ưu tiên | LC # | Package | Hàm cần viết | Pattern cốt lõi |
| :---: | :---: | :--- | :--- | :--- |
| **P0** | 11 | `twopointers/maxarea` | `MaxArea` | Thu hẹp con trỏ phía cột thấp hơn |
| **P1** | 1679 | `twopointers/maxksumpairs` | `MaxOperations` | Sort + Two pointers hoặc Hash Map đếm |
| P2 | 283 | `twopointers/movezeroes` | `MoveZeroes` | Con trỏ slow/fast hoán đổi in-place |
| P2 | 392 | `twopointers/issubsequence` | `IsSubsequence` | Duyệt tuần tự 2 chuỗi |

### 3. Sliding Window (4 bài)
| Mức ưu tiên | LC # | Package | Hàm cần viết | Pattern cốt lõi |
| :---: | :---: | :--- | :--- | :--- |
| **P0** | 1004 | `slidingwindow/maxonesiii` | `LongestOnes` | Cửa sổ trượt co giãn đếm số 0 <= k |
| **P1** | 1493 | `slidingwindow/longestsubarrayones` | `LongestSubarray` | Cửa sổ trượt chứa tối đa 1 số 0 |
| P2 | 643 | `slidingwindow/maxavgsubarray` | `FindMaxAverage` | Cửa sổ trượt kích thước cố định k |
| P2 | 1456 | `slidingwindow/maxvowels` | `MaxVowels` | Cửa sổ trượt kích thước cố định k |

### 4. Prefix Sum (2 bài)
| Mức ưu tiên | LC # | Package | Hàm cần viết | Pattern cốt lõi |
| :---: | :---: | :--- | :--- | :--- |
| **P1** | 724 | `prefixsum/pivotindex` | `PivotIndex` | `leftSum == totalSum - leftSum - nums[i]` |
| P2 | 1732 | `prefixsum/highestaltitude` | `LargestAltitude` | Cộng dồn prefix sum |

### 5. Hash Map / Set (4 bài)
| Mức ưu tiên | LC # | Package | Hàm cần viết | Pattern cốt lõi |
| :---: | :---: | :--- | :--- | :--- |
| **P0** | 2352 | `hashmap/equalrowcol` | `EqualPairs` | Đưa mảng/chuỗi khóa hàng vào map đếm |
| **P1** | 1657 | `hashmap/closestr` | `CloseStrings` | So khớp tập ký tự & đa tập tần suất `[26]int` |
| P2 | 2215 | `hashmap/diffarrays` | `FindDifference` | Set lookup `map[int]struct{}` |
| P2 | 1207 | `hashmap/uniqueoccurrences` | `UniqueOccurrences` | Map tần suất + Set kiểm tra trùng |

### 6. Stack (3 bài)
| Mức ưu tiên | LC # | Package | Hàm cần viết | Pattern cốt lõi |
| :---: | :---: | :--- | :--- | :--- |
| **P0** | 394 | `stack/decodestring` | `DecodeString` | Stack lưu cặp `(prevStr, repeatCount)` |
| **P0** | 735 | `stack/asteroidcollision` | `AsteroidCollision` | Stack mô phỏng va chạm hướng phải-trái |
| P2 | 2390 | `stack/removestars` | `RemoveStars` | Byte slice làm stack |

### 7. Queue (2 bài)
| Mức ưu tiên | LC # | Package | Hàm cần viết | Pattern cốt lõi |
| :---: | :---: | :--- | :--- | :--- |
| **P0** | 933 | `queue/recentcalls` | `RecentCounter.Ping` | Sliding time-window queue *(rất sát Rate Limiter!)* |
| **P1** | 649 | `queue/dota2senate` | `PredictPartyVictory` | Hai hàng đợi lưu chỉ số vòng tròn `idx + n` |

### 8. Linked List (4 bài)
| Mức ưu tiên | LC # | Package | Hàm cần viết | Pattern cốt lõi |
| :---: | :---: | :--- | :--- | :--- |
| **P0** | 206 | `linkedlist/reverse` *(có sẵn)* | `ReverseList` | Đảo con trỏ in-place O(1) space |
| **P1** | 2130 | `linkedlist/maxtwinsum` | `PairSum` | Fast/Slow tìm giữa + đảo nửa sau |
| **P1** | 328 | `linkedlist/oddeven` | `OddEvenList` | Tách và nối 2 chuỗi con chẵn/lẻ |
| P2 | 2095 | `linkedlist/deletemiddle` | `DeleteMiddle` | Fast/Slow pointers xóa node giữa |

### 9. Binary Tree — DFS (6 bài)
| Mức ưu tiên | LC # | Package | Hàm cần viết | Pattern cốt lõi |
| :---: | :---: | :--- | :--- | :--- |
| **P0** | 236 | `tree/lca` | `LowestCommonAncestor` | Đệ quy post-order tìm LCA kinh điển |
| **P0** | 437 | `tree/pathsumiii` | `PathSum` | Prefix Sum Hash Map trên đường DFS |
| **P1** | 1448 | `tree/goodnodes` | `GoodNodes` | Truyền `maxSoFar` theo nhánh DFS |
| **P1** | 1372 | `tree/longestzigzag` | `LongestZigZag` | DFS truyền độ dài hướng trái/phải |
| P2 | 104 | `tree/maxdepth` | `MaxDepth` | DFS cơ bản |
| P2 | 872 | `tree/leafsimilar` | `LeafSimilar` | Thu thập dãy lá DFS |

### 10. Binary Tree — BFS (2 bài)
| Mức ưu tiên | LC # | Package | Hàm cần viết | Pattern cốt lõi |
| :---: | :---: | :--- | :--- | :--- |
| **P0** | 199 | `tree/rightsideview` | `RightSideView` | BFS lấy node cuối mỗi tầng |
| P2 | 1161 | `tree/maxlevelsum` | `MaxLevelSum` | BFS tính tổng từng tầng |

### 11. Binary Search Tree (2 bài)
| Mức ưu tiên | LC # | Package | Hàm cần viết | Pattern cốt lõi |
| :---: | :---: | :--- | :--- | :--- |
| **P1** | 450 | `bst/deletenode` | `DeleteNode` | Thay bằng inorder successor khi có đủ 2 con |
| P2 | 700 | `bst/searchbst` | `SearchBST` | Thu hẹp nửa cây theo khóa |

### 12. Graphs — DFS (4 bài)
| Mức ưu tiên | LC # | Package | Hàm cần viết | Pattern cốt lõi |
| :---: | :---: | :--- | :--- | :--- |
| **P0** | 399 | `graph/evaluatedivision` | `CalcEquation` | Đồ thị có trọng số (nhân tỷ số dọc đường đi) |
| **P0** | 1466 | `graph/reorderroutes` | `MinReorder` | DFS từ gốc 0 đếm cạnh xuôi chiều gốc -> con |
| **P1** | 547 | `graph/provinces` | `FindCircleNum` | Đếm thành phần liên thông / Union-Find |
| P2 | 841 | `graph/keysandrooms` | `CanVisitAllRooms` | DFS/BFS đánh dấu visited |

### 13. Graphs — BFS (2 bài)
| Mức ưu tiên | LC # | Package | Hàm cần viết | Pattern cốt lõi |
| :---: | :---: | :--- | :--- | :--- |
| **P0** | 994 | `graph/rottingoranges` | `OrangesRotting` | Multi-source BFS đồng thời từ mọi quả hỏng |
| **P1** | 1926 | `graph/nearestexit` | `NearestExit` | Shortest path BFS trên lưới |

### 14. Heap / Priority Queue (4 bài — luyện `container/heap` trong Go!)
| Mức ưu tiên | LC # | Package | Hàm cần viết | Pattern cốt lõi |
| :---: | :---: | :--- | :--- | :--- |
| **P0** | 215 | `heap/kthlargest` | `FindKthLargest` | Min-Heap kích thước k hoặc Quickselect |
| **P0** | 2542 | `heap/maxsubseqscore` | `MaxScore` | Sort giảm theo `nums2` + Min-Heap giữ top-k `nums1` |
| **P1** | 2462 | `heap/totalcostworkers` | `TotalCost` | Hai Min-Heap đầu & cuối mảng |
| P2 | 2336 | `heap/smallestinfset` | `SmallestInfiniteSet` | Biến `curSmallest` + Min-Heap + Set |

### 15. Binary Search (4 bài)
| Mức ưu tiên | LC # | Package | Hàm cần viết | Pattern cốt lõi |
| :---: | :---: | :--- | :--- | :--- |
| **P0** | 875 | `binarysearch/kokobananas` | `MinEatingSpeed` | **Binary Search trên không gian đáp án** *(hay hỏi nhất!)* |
| **P1** | 162 | `binarysearch/findpeak` | `FindPeakElement` | So sánh `nums[mid]` và `nums[mid+1]` |
| **P1** | 2300 | `binarysearch/spellspotions` | `SuccessfulPairs` | Sort `potions` + lower bound binary search |
| P2 | 374 | `binarysearch/guessnumber` | `GuessNumber` | Binary search cổ điển |

### 16. Backtracking (2 bài)
| Mức ưu tiên | LC # | Package | Hàm cần viết | Pattern cốt lõi |
| :---: | :---: | :--- | :--- | :--- |
| **P0** | 17 | `backtrack/lettercombinations` | `LetterCombinations` | Quay lui sinh chuỗi cố định độ dài |
| **P1** | 216 | `backtrack/combinationsumiii` | `CombinationSum3` | Quay lui cắt nhánh theo tổng còn lại |

### 17. DP — 1D (4 bài)
| Mức ưu tiên | LC # | Package | Hàm cần viết | Pattern cốt lõi |
| :---: | :---: | :--- | :--- | :--- |
| **P0** | 198 | `dp/houserobber` | `Rob` | `dp[i] = max(dp[i-1], dp[i-2] + nums[i])` O(1) space |
| **P1** | 790 | `dp/dominotromino` | `NumTilings` | Quy hoạch động trạng thái đầy/khuyết góc |
| P2 | 746 | `dp/mincoststairs` | `MinCostClimbingStairs` | DP bậc thang cơ bản |
| P2 | 1137 | `dp/tribonacci` | `Tribonacci` | 3 biến trượt |

### 18. DP — Multidimensional (4 bài)
| Mức ưu tiên | LC # | Package | Hàm cần viết | Pattern cốt lõi |
| :---: | :---: | :--- | :--- | :--- |
| **P0** | 1143 | `dp/lcs` | `LongestCommonSubsequence` | DP bảng 2 chiều kinh điển |
| **P1** | 72 | `dp/editdistance` | `MinDistance` | Khoảng cách Levenshtein |
| **P1** | 714 | `dp/stockfee` | `MaxProfit` | Máy trạng thái 2 biến `cash` / `hold` |
| P2 | 62 | `dp/uniquepaths` | `UniquePaths` | DP lưới 1 hàng |

### 19. Bit Manipulation (3 bài)
| Mức ưu tiên | LC # | Package | Hàm cần viết | Pattern cốt lõi |
| :---: | :---: | :--- | :--- | :--- |
| **P1** | 338 | `bitmanip/countingbits` | `CountBits` | `ans[i] = ans[i >> 1] + (i & 1)` |
| P2 | 136 | `bitmanip/singlenumber` | `SingleNumber` | Phép XOR triệt tiêu cặp trùng |
| P2 | 1318 | `bitmanip/minflips` | `MinFlips` | Xét từng bit cuối `& 1` |

### 20. Trie (2 bài)
| Mức ưu tiên | LC # | Package | Hàm cần viết | Pattern cốt lõi |
| :---: | :---: | :--- | :--- | :--- |
| **P0** | 208 | `trie/implementtrie` | `Trie` | Cây tiền tố `[26]*node` + cờ `isEnd` |
| **P1** | 1268 | `trie/searchsuggestions` | `SuggestedProducts` | Sort + Binary Search prefix hoặc Trie |

### 21. Intervals (2 bài)
| Mức ưu tiên | LC # | Package | Hàm cần viết | Pattern cốt lõi |
| :---: | :---: | :--- | :--- | :--- |
| **P0** | 435 | `intervals/eraseoverlap` | `EraseOverlapIntervals` | **Sort theo `end` tăng dần** (Greedy interval scheduling) |
| **P1** | 452 | `intervals/minarrows` | `FindMinArrowShots` | Sort theo `end` tăng dần |

### 22. Monotonic Stack (2 bài)
| Mức ưu tiên | LC # | Package | Hàm cần viết | Pattern cốt lõi |
| :---: | :---: | :--- | :--- | :--- |
| **P0** | 739 | `monotonicstack/dailytemps` | `DailyTemperatures` | Decreasing monotonic stack lưu chỉ số |
| **P1** | 901 | `monotonicstack/stockspan` | `StockSpanner` | Decreasing monotonic stack lưu cặp `(price, span)` |

---

## Phụ lục: 11 Bài Bonus Thực Chiến Sẵn Có (Từ Bộ Gốc Của Bạn)
Các bài này tuy nằm ngoài LeetCode 75 nhưng lại **cực kỳ hay gặp** trong phỏng vấn Backend Go (đặc biệt là `design/lru`, `arrays/twosum`, `strings/longestsubstr`, `heap/topk`, `graph/islands`):
- `arrays/twosum` (LC 1 — *Đã giải*)
- `design/lru` (LC 146 — **Bắt buộc làm!** Rất hay được yêu cầu nâng cấp thêm `sync.Mutex` / sharded lock trong phỏng vấn Go)
- `strings/longestsubstr` (LC 3)
- `stack/parentheses` (LC 20)
- `binarysearch/rotated` (LC 33)
- `arrays/maxsubarray` (LC 53)
- `backtrack/subsets` (LC 78)
- `tree/levelorder` (LC 102)
- `graph/islands` (LC 200)
- `dp/coinchange` (LC 322)
- `heap/topk` (LC 347)
