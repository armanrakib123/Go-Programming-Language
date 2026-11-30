package raftdemo

import "testing"

func TestRaftQuorumElection(t *testing.T) {
	node := NewRaftNode(1, 5)
	node.StartElection()
	if node.ReceiveVote(true) {
		t.Fatal("2/5 votes should not win quorum")
	}
	if !node.ReceiveVote(true) || node.Role != Leader {
		t.Fatal("3/5 votes must elect Leader")
	}
}
