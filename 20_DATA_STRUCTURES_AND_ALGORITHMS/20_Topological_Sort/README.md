# Topological Sort (Kahn's BFS Algorithm — Course Schedule / Build Dependencies)

Directed Acyclic Graph (DAG)-এ নির্ভরতা অনুযায়ী অর্ডার বের করে। শেষে `len(order) != numNodes` হলে গ্রাফে **Cycle** আছে!
টেস্ট রান: `go test -v ./20_DATA_STRUCTURES_AND_ALGORITHMS/20_Topological_Sort`
