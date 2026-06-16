package models

import "time"

type ServerStat struct {
	ID            uint   `gorm:"primaryKey"`
	ServerIP      string `gorm:"uniqueIndex;not null"`
	QueryCount    int    `gorm:"default:1"`
	LastQueriedAt time.Time
}

type DNSRecord struct {
	Hostname string `json:"hostname"`
	Type     string `json:"type"`
	Data     string `json:"data"`
}

type DebugInfo struct {
	CacheTime       string    `json:"cacheTime"`
	Hostname        string    `json:"hostname"`
	IPAddress       string    `json:"ipAddress"`
	Port            int       `json:"port"`
	ProtocolVersion string    `json:"protocolVersion"`
	BlockedByMojang bool      `json:"blockedByMojang"`
	SRVRecord       string    `json:"srvRecord"`
	PingSuccess     bool      `json:"pingSuccess"`
	QuerySuccess    bool      `json:"querySuccess"`
	QueryError      string    `json:"queryError,omitempty"`
	Geo             []float64 `json:"geo,omitempty"`
}

type ServerStatus struct {
	Version     interface{} `json:"version,omitempty"`
	Players     interface{} `json:"players,omitempty"`
	Description interface{} `json:"description,omitempty"`
	Favicon     string      `json:"favicon,omitempty"`
	Debug       *DebugInfo  `json:"debug,omitempty"`
	DNSRecords  []DNSRecord `json:"dnsRecords,omitempty"`
}

type NodeResult struct {
	Node     string        `json:"node"`
	DelayMs  int64         `json:"delay_ms"`
	Success  bool          `json:"success"`
	Status   *ServerStatus `json:"status,omitempty"`
	ErrorMsg string        `json:"error,omitempty"`
	Geo      []float64     `json:"geo,omitempty"`
}

type PingResponse struct {
	Target  string       `json:"target"`
	Results []NodeResult `json:"results"`
}
