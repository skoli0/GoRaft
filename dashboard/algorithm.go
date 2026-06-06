package dashboard

var algorithmInfo = map[string]interface{}{
	"name":        "Raft Consensus",
	"description": "Raft elects a single leader that replicates log entries to followers. Clients write only through the leader; reads can hit any node.",
	"states": []map[string]string{
		{"name": "Follower", "role": "Passive — responds to RPCs from leaders and candidates."},
		{"name": "Candidate", "role": "Active — requests votes to become leader when election timeout fires."},
		{"name": "Leader", "role": "Active — accepts client writes, appends to log, replicates to followers."},
	},
	"rpcs": []map[string]string{
		{"name": "RequestVote", "role": "Candidates use this to gather votes during an election."},
		{"name": "AppendEntries", "role": "Leaders replicate log entries and send heartbeats."},
	},
	"safety": []string{
		"Election safety: at most one leader per term.",
		"Leader append-only: a leader never overwrites or deletes entries in its log.",
		"Log matching: if two logs contain an entry with the same index and term, the logs are identical in all preceding entries.",
		"Leader completeness: if a log entry is committed in a given term, it will be present in the logs of all leaders in higher-numbered terms.",
		"State machine safety: if a server has applied a log entry at a given index, no other server will ever apply a different entry for the same index.",
	},
	"metrics": map[string]string{
		"term":          "Current election term — monotonically increases on each election.",
		"commit_index":  "Highest log index known to be committed (replicated on a quorum).",
		"applied_index": "Highest log index applied to the state machine.",
		"last_log_index": "Index of the last entry in the local log.",
		"fsm_pending":   "Number of committed entries waiting to be applied.",
	},
}
