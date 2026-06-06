package main

import (
	"fmt"
	"log"
	"os"

	"github.com/spf13/viper"
	"ysf/raftsample/dashboard"
)

const (
	dashboardPort  = "DASHBOARD_PORT"
	dashboardNodes = "DASHBOARD_NODES"
)

func main() {
	v := viper.New()
	v.AutomaticEnv()
	v.SetDefault(dashboardPort, "3000")

	port := v.GetString(dashboardPort)
	nodesRaw := v.GetString(dashboardNodes)

	nodes, err := dashboard.ParseNodes(nodesRaw)
	if err != nil {
		log.Fatalf("invalid node config: %s", err)
	}

	log.Printf("dashboard listening on :%s", port)
	log.Printf("monitoring %d node(s):", len(nodes))
	for _, n := range nodes {
		log.Printf("  %s -> %s", n.ID, n.URL)
	}

	collector := dashboard.NewCollector(nodes)
	server := dashboard.NewServer(fmt.Sprintf(":%s", port), collector)
	if err := server.Start(); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "dashboard error: %s\n", err)
		os.Exit(1)
	}
}
