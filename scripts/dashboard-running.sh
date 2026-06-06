#!/bin/bash
# Exit 0 when the raft dashboard responds on DASHBOARD_PORT (default 3000).
PORT="${DASHBOARD_PORT:-3000}"
curl -sf "http://localhost:${PORT}/api/algorithm" >/dev/null 2>&1
