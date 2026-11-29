package cache

import (
	"crypto/sha256"
	"fmt"
	"time"
)

type TTL struct {
	L1 time.Duration
	L2 time.Duration
}

var TTLs = map[string]TTL{
	"recon":     {L1: 30 * time.Minute, L2: 2 * time.Hour},
	"crawl":     {L1: 15 * time.Minute, L2: time.Hour},
	"config":    {L1: 20 * time.Minute, L2: time.Hour},
	"injection": {L1: 10 * time.Minute, L2: 30 * time.Minute},
	"xss":       {L1: 10 * time.Minute, L2: 30 * time.Minute},
	"authn":     {L1: 10 * time.Minute, L2: 30 * time.Minute},
	"authz":     {L1: 10 * time.Minute, L2: 30 * time.Minute},
	"ssrf":      {L1: 10 * time.Minute, L2: 30 * time.Minute},
	"transport": {L1: 10 * time.Minute, L2: 30 * time.Minute},
	"api":       {L1: 10 * time.Minute, L2: 30 * time.Minute},
	"crypto":    {L1: 15 * time.Minute, L2: 45 * time.Minute},
	"fuzz":      {L1: 5 * time.Minute, L2: 15 * time.Minute},
	"exploit":   {L1: 5 * time.Minute, L2: 10 * time.Minute},
	"local":     {L1: 24 * time.Hour, L2: 24 * time.Hour},
}

var NegativeTTLs = map[string]time.Duration{
	"recon":     2 * time.Minute,
	"injection": 2 * time.Minute,
	"xss":       2 * time.Minute,
	"authn":     2 * time.Minute,
	"authz":     2 * time.Minute,
	"ssrf":      2 * time.Minute,
	"transport": 2 * time.Minute,
	"config":    2 * time.Minute,
	"api":       2 * time.Minute,
	"crypto":    2 * time.Minute,
	"fuzz":      time.Minute,
	"exploit":   time.Minute,
	"local":     0,
}

func CacheKey(targetURL, module, paramsHash string) string {
	h := sha256.Sum256([]byte(targetURL))
	return fmt.Sprintf("scan:%x:%s:%s", h, module, paramsHash)
}

func NegativeKey(targetHost, module string) string {
	return fmt.Sprintf("neg:%s:%s", targetHost, module)
}
