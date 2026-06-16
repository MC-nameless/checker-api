package config

import (
	"encoding/json"
	"log"
	"os"

	"github.com/joho/godotenv"
)

var (
	NodeSecretToken = "MC_CHECKER_SUPER_SECRET_2026"
	ServerPort      = ":8080"
	EdgeNodes       []NodeConfig
)

type NodeConfig struct {
	Name string    `json:"Name"`
	URL  string    `json:"URL"`
	Geo  []float64 `json:"Geo"`
}

func InitConfig() {
	_ = godotenv.Load()

	if token := os.Getenv("NODE_SECRET_TOKEN"); token != "" {
		NodeSecretToken = token
	}

	if port := os.Getenv("CENTRAL_PORT"); port != "" {
		ServerPort = port
	}

	nodesJSON := os.Getenv("EDGE_NODES")
	if nodesJSON != "" {
		err := json.Unmarshal([]byte(nodesJSON), &EdgeNodes)
		if err != nil {
			log.Fatalf("解析 EDGE_NODES 环境变量失败: %v\n请检查 JSON 格式是否正确！", err)
		}
	}
}
