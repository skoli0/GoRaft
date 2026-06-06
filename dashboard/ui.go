package dashboard

const dashboardHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Raft Cluster Dashboard</title>
  <style>
    :root {
      --bg: #0f1419;
      --surface: #1a2332;
      --border: #2d3a4f;
      --text: #e7ecf3;
      --muted: #8b9cb3;
      --leader: #f0b429;
      --follower: #3d8bfd;
      --candidate: #fd7e14;
      --down: #6c757d;
      --accent: #20c997;
      --danger: #e55353;
    }
    * { box-sizing: border-box; margin: 0; padding: 0; }
    body {
      font-family: "SF Mono", "Fira Code", "Consolas", monospace;
      background: var(--bg);
      color: var(--text);
      min-height: 100vh;
      line-height: 1.5;
    }
    header {
      padding: 1.25rem 2rem;
      border-bottom: 1px solid var(--border);
      display: flex;
      justify-content: space-between;
      align-items: center;
      flex-wrap: wrap;
      gap: 1rem;
      background: linear-gradient(180deg, #151d29 0%, var(--bg) 100%);
    }
    h1 { font-size: 1.25rem; font-weight: 600; letter-spacing: 0.02em; }
    h1 span { color: var(--accent); }
    .meta { color: var(--muted); font-size: 0.8rem; }
    .badge {
      display: inline-block;
      padding: 0.15rem 0.5rem;
      border-radius: 4px;
      font-size: 0.7rem;
      text-transform: uppercase;
      letter-spacing: 0.06em;
      font-weight: 600;
    }
    .badge-leader { background: rgba(240,180,41,0.2); color: var(--leader); border: 1px solid var(--leader); }
    .badge-follower { background: rgba(61,139,253,0.15); color: var(--follower); border: 1px solid var(--follower); }
    .badge-candidate { background: rgba(253,126,20,0.15); color: var(--candidate); border: 1px solid var(--candidate); }
    .badge-down { background: rgba(108,117,125,0.2); color: var(--down); border: 1px solid var(--down); }
    main {
      display: grid;
      grid-template-columns: 1fr 340px;
      gap: 1.5rem;
      padding: 1.5rem 2rem 2rem;
      max-width: 1400px;
      margin: 0 auto;
    }
    @media (max-width: 960px) {
      main { grid-template-columns: 1fr; }
    }
    section {
      background: var(--surface);
      border: 1px solid var(--border);
      border-radius: 10px;
      padding: 1.25rem;
    }
    section h2 {
      font-size: 0.75rem;
      text-transform: uppercase;
      letter-spacing: 0.1em;
      color: var(--muted);
      margin-bottom: 1rem;
    }
    .cluster-viz {
      position: relative;
      min-height: 280px;
      display: flex;
      align-items: center;
      justify-content: center;
      margin-bottom: 1.5rem;
    }
    .cluster-ring {
      position: relative;
      width: 320px;
      height: 320px;
    }
    .cluster-ring svg {
      position: absolute;
      inset: 0;
      width: 100%;
      height: 100%;
      pointer-events: none;
    }
    .cluster-ring svg line {
      stroke: var(--border);
      stroke-width: 2;
      stroke-dasharray: 6 4;
      opacity: 0.7;
    }
    .cluster-ring svg line.to-leader {
      stroke: var(--leader);
      opacity: 0.9;
      stroke-dasharray: none;
    }
    .node-orbit {
      position: absolute;
      width: 110px;
      transform: translate(-50%, -50%);
    }
    .node-card {
      background: #121a24;
      border: 2px solid var(--border);
      border-radius: 10px;
      padding: 0.75rem;
      text-align: center;
      transition: border-color 0.2s, box-shadow 0.2s;
    }
    .node-card.leader { border-color: var(--leader); box-shadow: 0 0 20px rgba(240,180,41,0.25); }
    .node-card.follower { border-color: var(--follower); }
    .node-card.candidate { border-color: var(--candidate); }
    .node-card.down { border-color: var(--down); opacity: 0.7; }
    .node-id { font-weight: 700; font-size: 0.95rem; margin-bottom: 0.25rem; }
    .node-url { font-size: 0.65rem; color: var(--muted); word-break: break-all; margin-bottom: 0.5rem; }
    .node-metrics {
      display: grid;
      grid-template-columns: 1fr 1fr;
      gap: 0.25rem 0.5rem;
      font-size: 0.65rem;
      text-align: left;
    }
    .node-metrics dt { color: var(--muted); }
    .node-metrics dd { font-weight: 600; }
    .log-bars { margin-top: 0.5rem; }
    .log-bar-row {
      display: grid;
      grid-template-columns: 80px 1fr 48px;
      align-items: center;
      gap: 0.5rem;
      font-size: 0.7rem;
      margin-bottom: 0.35rem;
    }
    .log-bar-label { color: var(--muted); }
    .log-bar-track {
      height: 8px;
      background: #0d1218;
      border-radius: 4px;
      overflow: hidden;
    }
    .log-bar-fill {
      height: 100%;
      border-radius: 4px;
      transition: width 0.4s ease;
    }
    .fill-commit { background: var(--accent); }
    .fill-applied { background: var(--follower); }
    .fill-last { background: var(--muted); }
    .algo-panel section { margin-bottom: 1rem; }
    .algo-panel ul { padding-left: 1.1rem; font-size: 0.8rem; color: var(--muted); }
    .algo-panel li { margin-bottom: 0.35rem; }
    .algo-panel p { font-size: 0.8rem; color: var(--muted); margin-bottom: 0.75rem; }
    .state-legend {
      display: flex;
      flex-wrap: wrap;
      gap: 0.75rem;
      margin-top: 1rem;
      font-size: 0.7rem;
      color: var(--muted);
    }
    .state-legend span::before {
      content: "";
      display: inline-block;
      width: 10px;
      height: 10px;
      border-radius: 2px;
      margin-right: 0.35rem;
      vertical-align: middle;
    }
    .legend-leader::before { background: var(--leader); }
    .legend-follower::before { background: var(--follower); }
    .legend-candidate::before { background: var(--candidate); }
    .legend-down::before { background: var(--down); }
    .error-text { color: var(--danger); font-size: 0.65rem; margin-top: 0.35rem; }
    .pulse { animation: pulse 2s ease-in-out infinite; }
    @keyframes pulse {
      0%, 100% { opacity: 1; }
      50% { opacity: 0.6; }
    }
  </style>
</head>
<body>
  <header>
    <div>
      <h1><span>Raft</span> Cluster Dashboard</h1>
      <p class="meta" id="status-line">Connecting…</p>
    </div>
    <div class="meta" id="cluster-meta"></div>
  </header>
  <main>
    <div>
      <section>
        <h2>Cluster Topology</h2>
        <div class="cluster-viz">
          <div class="cluster-ring" id="cluster-ring"></div>
        </div>
        <div class="state-legend">
          <span class="legend-leader">Leader</span>
          <span class="legend-follower">Follower</span>
          <span class="legend-candidate">Candidate</span>
          <span class="legend-down">Unreachable</span>
        </div>
      </section>
      <section style="margin-top:1.5rem">
        <h2>Log Replication</h2>
        <div id="log-bars"></div>
      </section>
    </div>
    <aside class="algo-panel">
      <section>
        <h2>Algorithm</h2>
        <p id="algo-desc"></p>
      </section>
      <section>
        <h2>Node States</h2>
        <ul id="algo-states"></ul>
      </section>
      <section>
        <h2>RPC Messages</h2>
        <ul id="algo-rpcs"></ul>
      </section>
      <section>
        <h2>Safety Properties</h2>
        <ul id="algo-safety"></ul>
      </section>
    </aside>
  </main>
  <script>
    const REFRESH_MS = 2000;
    let algo = null;

    function stateClass(node) {
      if (!node.reachable) return "down";
      const s = (node.stats && node.stats.state || "").toLowerCase();
      if (s === "leader") return "leader";
      if (s === "candidate") return "candidate";
      return "follower";
    }

    function badgeClass(node) {
      const c = stateClass(node);
      if (c === "leader") return "badge-leader";
      if (c === "candidate") return "badge-candidate";
      if (c === "down") return "badge-down";
      return "badge-follower";
    }

    function num(v) { return parseInt(v || "0", 10) || 0; }

    function renderCluster(data) {
      const ring = document.getElementById("cluster-ring");
      const nodes = data.nodes || [];
      const leaderIdx = nodes.findIndex(n => n.id === data.leader_id);
      const cx = 160, cy = 160, r = 120;
      let html = '<svg viewBox="0 0 320 320">';

      nodes.forEach((_, i) => {
        if (leaderIdx < 0 || i === leaderIdx) return;
        const a1 = (i / nodes.length) * 2 * Math.PI - Math.PI / 2;
        const a2 = (leaderIdx / nodes.length) * 2 * Math.PI - Math.PI / 2;
        const x1 = cx + r * Math.cos(a1), y1 = cy + r * Math.sin(a1);
        const x2 = cx + r * Math.cos(a2), y2 = cy + r * Math.sin(a2);
        html += '<line class="to-leader" x1="' + x1 + '" y1="' + y1 + '" x2="' + x2 + '" y2="' + y2 + '"/>';
      });
      html += '</svg>';

      nodes.forEach((node, i) => {
        const angle = (i / nodes.length) * 2 * Math.PI - Math.PI / 2;
        const x = cx + r * Math.cos(angle);
        const y = cy + r * Math.sin(angle);
        const cls = stateClass(node);
        const state = node.reachable ? (node.stats.state || "?") : "DOWN";
        const term = node.stats ? node.stats.term : "-";
        const commit = node.stats ? node.stats.commit_index : "-";
        const applied = node.stats ? node.stats.applied_index : "-";

        html += '<div class="node-orbit" style="left:' + x + 'px;top:' + y + 'px">';
        html += '<div class="node-card ' + cls + (cls === "leader" ? " pulse" : "") + '">';
        html += '<div class="node-id">' + escapeHtml(node.id) + '</div>';
        html += '<div class="node-url">' + escapeHtml(node.url) + '</div>';
        html += '<span class="badge ' + badgeClass(node) + '">' + escapeHtml(state) + '</span>';
        html += '<dl class="node-metrics">';
        html += '<dt>term</dt><dd>' + escapeHtml(term) + '</dd>';
        html += '<dt>commit</dt><dd>' + escapeHtml(commit) + '</dd>';
        html += '<dt>applied</dt><dd>' + escapeHtml(applied) + '</dd>';
        html += '</dl>';
        if (node.error) html += '<div class="error-text">' + escapeHtml(node.error) + '</div>';
        html += '</div></div>';
      });

      ring.innerHTML = html;

      document.getElementById("status-line").textContent =
        "Updated " + new Date(data.updated_at).toLocaleTimeString() + " · refresh every " + (REFRESH_MS/1000) + "s";
      document.getElementById("cluster-meta").innerHTML =
        'Leader: <strong>' + (data.leader_id || "none") + '</strong> · Term: <strong>' + (data.cluster_term || "-") + '</strong>';

      renderLogBars(nodes);
    }

    function renderLogBars(nodes) {
      const el = document.getElementById("log-bars");
      let maxIdx = 1;
      nodes.forEach(n => {
        if (!n.stats) return;
        maxIdx = Math.max(maxIdx, num(n.stats.last_log_index), num(n.stats.commit_index), num(n.stats.applied_index));
      });

      let html = "";
      nodes.forEach(n => {
        if (!n.reachable || !n.stats) {
          html += '<div class="log-bar-row"><span class="log-bar-label">' + escapeHtml(n.id) + '</span><span style="color:var(--muted);font-size:0.7rem">unreachable</span><span></span></div>';
          return;
        }
        const commit = num(n.stats.commit_index);
        const applied = num(n.stats.applied_index);
        const last = num(n.stats.last_log_index);
        const pct = v => Math.round((v / maxIdx) * 100);

        html += '<div style="margin-bottom:0.75rem"><div class="log-bar-row"><span class="log-bar-label">' + escapeHtml(n.id) + '</span><span></span><span>' + last + '</span></div>';
        html += '<div class="log-bar-row"><span class="log-bar-label">commit</span><div class="log-bar-track"><div class="log-bar-fill fill-commit" style="width:' + pct(commit) + '%"></div></div><span>' + commit + '</span></div>';
        html += '<div class="log-bar-row"><span class="log-bar-label">applied</span><div class="log-bar-track"><div class="log-bar-fill fill-applied" style="width:' + pct(applied) + '%"></div></div><span>' + applied + '</span></div></div>';
      });
      el.innerHTML = html;
    }

    function renderAlgo() {
      if (!algo) return;
      document.getElementById("algo-desc").textContent = algo.description;
      document.getElementById("algo-states").innerHTML = (algo.states || []).map(s =>
        '<li><strong>' + escapeHtml(s.name) + '</strong> — ' + escapeHtml(s.role) + '</li>').join("");
      document.getElementById("algo-rpcs").innerHTML = (algo.rpcs || []).map(r =>
        '<li><strong>' + escapeHtml(r.name) + '</strong> — ' + escapeHtml(r.role) + '</li>').join("");
      document.getElementById("algo-safety").innerHTML = (algo.safety || []).map(s =>
        '<li>' + escapeHtml(s) + '</li>').join("");
    }

    function escapeHtml(s) {
      return String(s).replace(/&/g,"&amp;").replace(/</g,"&lt;").replace(/>/g,"&gt;").replace(/"/g,"&quot;");
    }

    async function loadAlgo() {
      const res = await fetch("/api/algorithm");
      algo = await res.json();
      renderAlgo();
    }

    async function refresh() {
      try {
        const res = await fetch("/api/cluster");
        const data = await res.json();
        renderCluster(data);
      } catch (e) {
        document.getElementById("status-line").textContent = "Error: " + e.message;
      }
    }

    loadAlgo();
    refresh();
    setInterval(refresh, REFRESH_MS);
  </script>
</body>
</html>`
