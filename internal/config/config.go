package config

const (
	NodeSecretToken = "MC_CHECKER_SUPER_SECRET_2026"
	ServerPort      = ":8080"
)

type NodeConfig struct {
	Name string
	URL  string
	Geo  []float64
}

// 定义边缘节点及其物理坐标
var EdgeNodes = []NodeConfig{
	{
		Name: "🇨🇳 广西节点",
		URL:  "http://localhost:8081",
		Geo:  []float64{23.1317, 113.266},
	},
}
