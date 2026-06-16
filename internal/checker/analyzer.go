package checker

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"mc-central-api/internal/models"
)

var (
	mojangBlockedHashes map[string]bool
	mojangMutex         sync.RWMutex
	lastFetch           time.Time
)

func FetchBlockedServers() {
	// 缓存 1 小时
	if time.Since(lastFetch) < time.Hour && mojangBlockedHashes != nil {
		return
	}

	resp, err := http.Get("https://sessionserver.mojang.com/blockedservers")
	if err != nil {
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	lines := strings.Split(string(body), "\n")

	newHashes := make(map[string]bool)
	for _, line := range lines {
		hash := strings.TrimSpace(line)
		if hash != "" {
			newHashes[hash] = true
		}
	}

	mojangMutex.Lock()
	mojangBlockedHashes = newHashes
	lastFetch = time.Now()
	mojangMutex.Unlock()
}

func IsBlockedByMojang(address string) bool {
	FetchBlockedServers()

	h := sha1.New()
	h.Write([]byte(strings.ToLower(address)))
	hashStr := hex.EncodeToString(h.Sum(nil))

	mojangMutex.RLock()
	defer mojangMutex.RUnlock()
	return mojangBlockedHashes[hashStr]
}

func AnalyzeDNS(domain string) ([]models.DNSRecord, string, int, string) {
	var records []models.DNSRecord
	realIP := domain
	realPort := 25565
	srvMsg := "No SRV record found."

	_, srvs, err := net.LookupSRV("minecraft", "tcp", domain)
	if err == nil && len(srvs) > 0 {
		srv := srvs[0]
		records = append(records, models.DNSRecord{
			Hostname: fmt.Sprintf("_minecraft._tcp.%s", domain),
			Type:     "SRV",
			Data:     fmt.Sprintf("%d %d %d %s", srv.Priority, srv.Weight, srv.Port, srv.Target),
		})

		target := strings.TrimSuffix(srv.Target, ".")
		realPort = int(srv.Port)

		cname, _ := net.LookupCNAME(target)
		if cname != "" && cname != target+"." {
			srvMsg = "Yes, but CNAME record detected in target field. Target should only be an A/AAAA record."
			records = append(records, models.DNSRecord{
				Hostname: target,
				Type:     "CNAME",
				Data:     strings.TrimSuffix(cname, "."),
			})
			target = strings.TrimSuffix(cname, ".")
		} else {
			srvMsg = "Yes"
		}
		realIP = target
	}

	ips, err := net.LookupIP(realIP)
	if err == nil && len(ips) > 0 {
		for _, ip := range ips {
			if ip.To4() != nil {
				records = append(records, models.DNSRecord{
					Hostname: realIP,
					Type:     "A",
					Data:     ip.String(),
				})
				realIP = ip.String()
				break
			}
		}
	}

	return records, realIP, realPort, srvMsg
}
