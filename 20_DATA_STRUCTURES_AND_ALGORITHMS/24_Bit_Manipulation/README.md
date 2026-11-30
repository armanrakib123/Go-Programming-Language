# Bit Manipulation (XOR Tricks, Brian Kernighan's Popcount, Subsets Bitmask)

- `x & (x - 1)` সর্বডানের set bit (`1`) মুছে দেয় -> Power of 2 চেক: `x > 0 && x&(x-1) == 0`!
- `x ^ x = 0`, `x ^ 0 = x` -> Single Number O(1) স্পেসে!
টেস্ট রান: `go test -v ./20_DATA_STRUCTURES_AND_ALGORITHMS/24_Bit_Manipulation`
