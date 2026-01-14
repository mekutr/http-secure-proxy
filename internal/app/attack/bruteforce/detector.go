package bruteforce

import (
	"sync"
	"time"
)

const (
	defaultWindowDuration    = time.Minute
	defaultMaxIpTokenCount   = 5
	defaultMaxTokenOnlyCount = 10
	defaultMaxIpOnlyCount    = 20
)

type counter struct {
	timestamps []time.Time
	lastSeen   time.Time
}

type Detector struct {
	// mutex is used to run only one detection at a time to avoid any race conditions
	mu sync.Mutex

	// defines the counter window
	// ony cares about the attacks that are in the defined sliding window range
	window time.Duration

	ipToken   map[string]*counter // counter for detecting how many times ip+token failed
	tokenOnly map[string]*counter // counter for how many times token failed, regardless of ip
	ipOnly    map[string]*counter // counter for how many times ip failed, regardless of token

	// Thresholds
	// Defines how much failure is too much
	maxIpTokenCount   int
	maxTokenOnlyCount int
	maxIpOnlyCount    int
}

// detect detects failures and returns reasons
func (d *Detector) Detect(ip string, token string) []string {
	d.mu.Lock()
	defer d.mu.Unlock()

	var reasons []string
	now := time.Now()

	ipKey := ip
	tokenKey := token
	ipTokenKey := ip + "|" + token

	ipTokenCount := d.hit(d.ipToken, ipTokenKey, now)
	tokenCount := d.hit(d.tokenOnly, tokenKey, now)
	ipCount := d.hit(d.ipOnly, ipKey, now)

	if ipTokenCount >= d.maxIpTokenCount {
		reasons = append(reasons, "high ip-token count")
	}
	if tokenCount >= d.maxTokenOnlyCount {
		reasons = append(reasons, "high token count")
	}
	if ipCount >= d.maxIpOnlyCount {
		reasons = append(reasons, "high ip count")
	}

	return reasons
}

// increments counter
func (d *Detector) hit(m map[string]*counter, key string, now time.Time) int {
	c, ok := m[key]
	if !ok {
		c = &counter{}
		m[key] = c
	}

	d.prune(c, now)

	c.timestamps = append(c.timestamps, now)
	c.lastSeen = now

	return len(c.timestamps)
}

// prune removes timestamps that are out the sliding window range
func (d *Detector) prune(c *counter, now time.Time) {
	cutoff := now.Add(-d.window)

	i := 0
	for ; i < len(c.timestamps); i++ {
		if !cutoff.After(c.timestamps[i]) {
			break
		}
	}

	c.timestamps = c.timestamps[i:]
}

func New() *Detector {
	return &Detector{
		window: defaultWindowDuration,

		ipToken:   make(map[string]*counter),
		ipOnly:    make(map[string]*counter),
		tokenOnly: make(map[string]*counter),

		maxIpTokenCount:   defaultMaxIpTokenCount,
		maxTokenOnlyCount: defaultMaxTokenOnlyCount,
		maxIpOnlyCount:    defaultMaxIpOnlyCount,
	}
}
