// Package hashing এ HashMap ও HashSet ভিত্তিক ক্লাসিক সমস্যা এবং একটি Open-Addressing HashMap ইমপ্লিমেন্টেশন রয়েছে।
//
// রান করার কমান্ড: go test -v ./20_DATA_STRUCTURES_AND_ALGORITHMS/04_Hashing
package hashing

// TwoSum — O(n) Time, O(n) Space
// দুটি সংখ্যার যোগফল target হলে তাদের ইনডেক্স রিটার্ন করে।
func TwoSum(nums []int, target int) []int {
	indexMap := make(map[int]int, len(nums))
	for i, num := range nums {
		if j, ok := indexMap[target-num]; ok {
			return []int{j, i}
		}
		indexMap[num] = i
	}
	return nil
}

// LongestConsecutive — O(n) Time, O(n) Space
// আনসর্টেড অ্যারেতে সবচেয়ে বড় ক্রমিক অনুক্রমের (consecutive sequence) দৈর্ঘ্য বের করে।
func LongestConsecutive(nums []int) int {
	set := make(map[int]struct{}, len(nums))
	for _, n := range nums {
		set[n] = struct{}{}
	}

	best := 0
	for n := range set {
		// শুধুমাত্র অনুক্রমের প্রথম উপাদান থেকেই গোনা শুরু করি, ফলে প্রতিটি সংখ্যা সর্বোচ্চ ২ বার ভিজিট হয়
		if _, hasPrev := set[n-1]; !hasPrev {
			curr := n
			length := 1
			for {
				if _, hasNext := set[curr+1]; !hasNext {
					break
				}
				curr++
				length++
			}
			if length > best {
				best = length
			}
		}
	}
	return best
}

// SubarraySumEqualsK — O(n) Time, O(n) Space
// নেগেটিভ সংখ্যা থাকলেও কাজ করে (Prefix Sum + HashMap)।
func SubarraySumEqualsK(nums []int, k int) int {
	prefixCount := map[int]int{0: 1}
	currSum, total := 0, 0
	for _, num := range nums {
		currSum += num
		if cnt, ok := prefixCount[currSum-k]; ok {
			total += cnt
		}
		prefixCount[currSum]++
	}
	return total
}

// TopKFrequent — O(n) Time, O(n) Space
// Bucket Sort ব্যবহার করে সর্টিং ছাড়াই O(n) সময়ে সবচেয়ে বেশি বার আসা k-টি সংখ্যা বের করে।
func TopKFrequent(nums []int, k int) []int {
	if k <= 0 || len(nums) == 0 {
		return nil
	}
	freq := make(map[int]int)
	for _, n := range nums {
		freq[n]++
	}

	buckets := make([][]int, len(nums)+1)
	for num, count := range freq {
		buckets[count] = append(buckets[count], num)
	}

	res := make([]int, 0, k)
	for count := len(buckets) - 1; count >= 0 && len(res) < k; count-- {
		for _, num := range buckets[count] {
			res = append(res, num)
			if len(res) == k {
				break
			}
		}
	}
	return res
}

// HashMap — Linear Probing (Open Addressing) দিয়ে তৈরি নিজস্ব HashMap।
// ইন্টারভিউতে "Design HashMap" প্রশ্নের জন্য আদর্শ।
type entry struct {
	key     int
	val     int
	used    bool
	deleted bool
}

type HashMap struct {
	table []entry
	size  int
}

func NewHashMap(initialCap int) *HashMap {
	if initialCap < 8 {
		initialCap = 8
	}
	return &HashMap{table: make([]entry, initialCap)}
}

func (m *HashMap) hash(key int) int {
	if key < 0 {
		key = -key
	}
	return key % len(m.table)
}

func (m *HashMap) Put(key, val int) {
	if float64(m.size+1)/float64(len(m.table)) > 0.7 {
		m.rehash()
	}
	idx := m.hash(key)
	firstDeleted := -1
	for i := 0; i < len(m.table); i++ {
		pos := (idx + i) % len(m.table)
		e := &m.table[pos]
		if !e.used {
			if firstDeleted != -1 {
				pos = firstDeleted
			}
			m.table[pos] = entry{key: key, val: val, used: true}
			m.size++
			return
		}
		if e.deleted {
			if firstDeleted == -1 {
				firstDeleted = pos
			}
			continue
		}
		if e.key == key {
			e.val = val
			return
		}
	}
}

func (m *HashMap) Get(key int) (int, bool) {
	idx := m.hash(key)
	for i := 0; i < len(m.table); i++ {
		pos := (idx + i) % len(m.table)
		e := m.table[pos]
		if !e.used {
			return 0, false
		}
		if !e.deleted && e.key == key {
			return e.val, true
		}
	}
	return 0, false
}

func (m *HashMap) Delete(key int) {
	idx := m.hash(key)
	for i := 0; i < len(m.table); i++ {
		pos := (idx + i) % len(m.table)
		e := &m.table[pos]
		if !e.used {
			return
		}
		if !e.deleted && e.key == key {
			e.deleted = true
			m.size--
			return
		}
	}
}

func (m *HashMap) rehash() {
	old := m.table
	m.table = make([]entry, len(old)*2)
	m.size = 0
	for _, e := range old {
		if e.used && !e.deleted {
			m.Put(e.key, e.val)
		}
	}
}
