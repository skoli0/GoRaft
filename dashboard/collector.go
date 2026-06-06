package dashboard

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
	"sync"
	"time"
)

// NodeConfig identifies a raft node HTTP endpoint.
type NodeConfig struct {
	ID  string `json:"id"`
	URL string `json:"url"`
}

// NodeStatus is the polled state of a single node.
type NodeStatus struct {
	ID        string            `json:"id"`
	URL       string            `json:"url"`
	Reachable bool              `json:"reachable"`
	Error     string            `json:"error,omitempty"`
	Stats     map[string]string `json:"stats,omitempty"`
}

// ClusterStatus is the aggregated cluster view.
type ClusterStatus struct {
	Nodes       []NodeStatus `json:"nodes"`
	LeaderID    string       `json:"leader_id"`
	ClusterTerm string       `json:"cluster_term"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

type statsResponse struct {
	Data map[string]string `json:"data"`
}

// Collector polls raft nodes for their stats.
type Collector struct {
	nodes  []NodeConfig
	client *http.Client
}

// NewCollector creates a collector for the given nodes.
func NewCollector(nodes []NodeConfig) *Collector {
	return &Collector{
		nodes: nodes,
		client: &http.Client{
			Timeout: 3 * time.Second,
		},
	}
}

// Poll fetches stats from every configured node.
func (c *Collector) Poll() ClusterStatus {
	status := ClusterStatus{
		Nodes:     make([]NodeStatus, 0, len(c.nodes)),
		UpdatedAt: time.Now().UTC(),
	}

	var wg sync.WaitGroup
	results := make([]NodeStatus, len(c.nodes))

	for i, node := range c.nodes {
		wg.Add(1)
		go func(i int, node NodeConfig) {
			defer wg.Done()
			results[i] = c.pollNode(node)
		}(i, node)
	}

	wg.Wait()
	status.Nodes = results

	for _, n := range status.Nodes {
		if !n.Reachable {
			continue
		}
		if n.Stats["state"] == "Leader" {
			status.LeaderID = n.ID
		}
		if term := n.Stats["term"]; term != "" {
			if status.ClusterTerm == "" || term > status.ClusterTerm {
				status.ClusterTerm = term
			}
		}
	}

	return status
}

func (c *Collector) pollNode(node NodeConfig) NodeStatus {
	result := NodeStatus{
		ID:  node.ID,
		URL: node.URL,
	}

	base := strings.TrimRight(node.URL, "/")
	resp, err := c.client.Get(base + "/raft/stats")
	if err != nil {
		result.Error = err.Error()
		return result
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		result.Error = err.Error()
		return result
	}

	if resp.StatusCode != http.StatusOK {
		result.Error = fmt.Sprintf("HTTP %d: %s", resp.StatusCode, string(body))
		return result
	}

	var payload statsResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		result.Error = err.Error()
		return result
	}

	result.Reachable = true
	result.Stats = payload.Data
	return result
}

// ParseNodes parses "id:url,id:url" from environment.
func ParseNodes(raw string) ([]NodeConfig, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return DefaultNodes(), nil
	}

	parts := strings.Split(raw, ",")
	nodes := make([]NodeConfig, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		sep := strings.Index(part, ":")
		if sep <= 0 {
			return nil, fmt.Errorf("invalid node %q: expected id:url", part)
		}
		id := strings.TrimSpace(part[:sep])
		url := strings.TrimSpace(part[sep+1:])
		if !strings.HasPrefix(url, "http") {
			url = "http://" + url
		}
		nodes = append(nodes, NodeConfig{ID: id, URL: url})
	}
	if len(nodes) == 0 {
		return nil, fmt.Errorf("no nodes configured")
	}
	return nodes, nil
}

// DefaultNodes matches host ports when monitoring a compose cluster locally.
func DefaultNodes() []NodeConfig {
	return []NodeConfig{
		{ID: "node1", URL: "http://localhost:2221"},
		{ID: "node2", URL: "http://localhost:2222"},
		{ID: "node3", URL: "http://localhost:2223"},
		{ID: "node4", URL: "http://localhost:2224"},
		{ID: "node5", URL: "http://localhost:2225"},
	}
}
