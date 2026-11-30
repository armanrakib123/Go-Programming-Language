# Binary Search Trees (Validate BST with Range Bounds, Kth Smallest)

**কমন মিসটেক:** `node.Left.Val < node.Val && node.Right.Val > node.Val` চেক করলে হবে না—পুরো বাম সাবট্রি `min < val < max` সীমার মধ্যে থাকতে হবে!
টেস্ট রান: `go test -v ./20_DATA_STRUCTURES_AND_ALGORITHMS/16_Binary_Search_Trees`
