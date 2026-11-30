package lldproblems

// SplitwiseBalance প্রতি ইউজারের নেট ব্যালেন্স হিসাব করে।
func NetBalances(txs [][3]int) map[int]int {
	// [from, to, amount]
	bal := make(map[int]int)
	for _, tx := range txs {
		bal[tx[0]] -= tx[2]
		bal[tx[1]] += tx[2]
	}
	return bal
}
