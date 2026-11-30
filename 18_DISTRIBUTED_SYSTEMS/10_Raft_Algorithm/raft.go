package raftdemo

type Role int

const (
	Follower Role = iota
	Candidate
	Leader
)

// RaftNode Raft স্টেট মেশিনের Leader Election ও Quorum ভোট গণনা মডেল করে।
type RaftNode struct {
	ID          int
	Term        int
	Role        Role
	VotedFor    int
	Votes       int
	ClusterSize int
}

func NewRaftNode(id, clusterSize int) *RaftNode {
	return &RaftNode{ID: id, Role: Follower, VotedFor: -1, ClusterSize: clusterSize}
}

func (n *RaftNode) StartElection() {
	n.Term++
	n.Role = Candidate
	n.VotedFor = n.ID
	n.Votes = 1
}

func (n *RaftNode) ReceiveVote(granted bool) bool {
	if n.Role != Candidate || !granted {
		return false
	}
	n.Votes++
	if n.Votes > n.ClusterSize/2 {
		n.Role = Leader
		return true
	}
	return false
}
