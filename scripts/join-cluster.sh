#!/bin/bash
set -euo pipefail

LEADER_URL="${LEADER_URL:-http://localhost:2221}"
MAX_WAIT="${MAX_WAIT:-60}"

join_node() {
	local node_id="$1"
	local raft_address="$2"
	echo "Joining ${node_id} at ${raft_address}..."
	curl -sf -X POST "${LEADER_URL}/raft/join" \
		-H 'Content-Type: application/json' \
		-d "{\"node_id\": \"${node_id}\", \"raft_address\": \"${raft_address}\"}"
	echo
}

echo "Waiting for leader at ${LEADER_URL}..."
for ((i = 0; i < MAX_WAIT; i++)); do
	if curl -sf "${LEADER_URL}/raft/stats" | grep -q '"state":"Leader"'; then
		echo "Leader ready."
		break
	fi
	if [[ $i -eq $((MAX_WAIT - 1)) ]]; then
		echo "Error: no leader at ${LEADER_URL} after ${MAX_WAIT}s"
		echo "Reset the cluster (make reset-cluster) and try again."
		exit 1
	fi
	sleep 1
done

# raft_address must be reachable from the leader container on the compose network.
# Use service names (node_2, node_3, ...) and each container's internal RAFT_PORT (1111).
join_node node2 node_2:1111
join_node node3 node_3:1111
join_node node4 node_4:1111
join_node node5 node_5:1111

echo "Done. Checking cluster state..."
for port in 2221 2222 2223 2224 2225; do
	state=$(curl -sf "http://localhost:${port}/raft/stats" | sed -n 's/.*"state":"\([^"]*\)".*/\1/p')
	echo "  :${port} -> ${state:-unreachable}"
done
