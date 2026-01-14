package bruteforce

import (
	"sync"
	"time"
)

const (
	defaultWindowDuration = time.Minute
	defaultMaxIpUserCount = 5
	defaultMaxUserCount   = 10
	defaultMaxIpOnlyCount = 20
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

	ipUser   map[string]*counter // counter for detecting how many times ip+user failed
	userOnly map[string]*counter // counter for how many times user failed, regardless of ip
	ipOnly   map[string]*counter // counter for how many times ip failed, regardless of username

	// Thresholds
	// Defines how much failure is too much
	maxIpUserCount   int
	maxUserOnlyCount int
	maxIpOnlyCount   int
}

// Detect detects failures and returns reasons
func (d *Detector) Detect(ip, username string) []string {
	d.mu.Lock()
	defer d.mu.Unlock()

	var reasons []string
	now := time.Now()

	ipKey := ip
	userKey := username
	ipUserKey := ip + "|" + username

	ipCount := d.hit(d.ipOnly, ipKey, now)
	userCount := d.hit(d.userOnly, userKey, now)
	ipUserCount := d.hit(d.ipUser, ipUserKey, now)

	if ipUserCount >= d.maxIpUserCount {
		reasons = append(reasons, "high ip-user count")
	}
	if userCount >= d.maxUserOnlyCount {
		reasons = append(reasons, "high user count")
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

		ipUser:   make(map[string]*counter),
		ipOnly:   make(map[string]*counter),
		userOnly: make(map[string]*counter),

		maxIpUserCount:   defaultMaxIpUserCount,
		maxUserOnlyCount: defaultMaxUserCount,
		maxIpOnlyCount:   defaultMaxIpOnlyCount,
	}
}
