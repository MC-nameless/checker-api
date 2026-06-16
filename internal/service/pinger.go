package service

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"mc-central-api/internal/checker"
	"mc-central-api/internal/config"
	"mc-central-api/internal/models"
)

func FetchAllNodes(targetInput string, edition string) models.PingResponse {
	host := targetInput
	userPort := 0

	if h, p, err := net.SplitHostPort(targetInput); err == nil {
		host = h
		userPort, _ = strconv.Atoi(p)
	}

	dnsRecords, realIP, realPort, srvMsg := checker.AnalyzeDNS(host)
	isBlocked := checker.IsBlockedByMojang(host)

	if userPort != 0 {
		realPort = userPort
		srvMsg = "Bypassed (User specified custom port)"
	} else if realPort == 25565 && edition == "bedrock" {
		realPort = 19132
	}

	targetGeo, _ := checker.GetLocationByIP(realIP)

	debugInfo := &models.DebugInfo{
		CacheTime:       time.Now().UTC().Format(time.RFC3339),
		Hostname:        host,
		IPAddress:       realIP,
		Port:            realPort,
		BlockedByMojang: isBlocked,
		SRVRecord:       srvMsg,
		QuerySuccess:    false, // 在做了在做了
		QueryError:      "Query protocol not implemented yet.",
		Geo:             targetGeo,
	}

	nodes := config.EdgeNodes
	results := make([]models.NodeResult, 0, len(nodes))
	var wg sync.WaitGroup
	var mu sync.Mutex

	client := &http.Client{Timeout: 8 * time.Second}

	for _, nodeConfig := range nodes {
		wg.Add(1)
		go func(node config.NodeConfig) {
			defer wg.Done()

			pingTarget := fmt.Sprintf("%s:%d", realIP, realPort)
			reqURL := fmt.Sprintf("%s/ping?ip=%s&edition=%s", node.URL, pingTarget, edition)

			res := fetchSingleNode(client, reqURL)

			res.Node = node.Name
			res.Geo = node.Geo

			if res.Success && res.Status != nil {
				res.Status.Debug = debugInfo
				res.Status.Debug.PingSuccess = true
				res.Status.DNSRecords = dnsRecords

				if ver, ok := res.Status.Version.(map[string]interface{}); ok {
					if name, exists := ver["name"]; exists {
						res.Status.Debug.ProtocolVersion = fmt.Sprintf("%v", name)
					}
				}
			}

			mu.Lock()
			results = append(results, res)
			mu.Unlock()
		}(nodeConfig)
	}

	wg.Wait()

	return models.PingResponse{
		Target:  targetInput,
		Results: results,
	}
}

func fetchSingleNode(client *http.Client, reqURL string) models.NodeResult {
	req, err := http.NewRequest("GET", reqURL, nil)
	if err != nil {
		return models.NodeResult{Success: false, ErrorMsg: "构建节点请求失败"}
	}

	req.Header.Add("X-Node-Token", config.NodeSecretToken)

	resp, err := client.Do(req)
	if err != nil {
		return models.NodeResult{Success: false, ErrorMsg: "节点离线或测速超时"}
	}
	defer resp.Body.Close()

	var nodeRes models.NodeResult
	if err := json.NewDecoder(resp.Body).Decode(&nodeRes); err != nil {
		return models.NodeResult{Success: false, ErrorMsg: "解析节点数据失败"}
	}

	return nodeRes
}
