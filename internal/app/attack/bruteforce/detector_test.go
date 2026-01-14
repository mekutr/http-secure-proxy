package bruteforce

import (
	"fmt"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDetectHighIpCount(t *testing.T) {
	detector := New()

	delta := defaultMaxIpUserCount
	var wg sync.WaitGroup
	wg.Add(delta)

	for i := 0; i < delta; i++ {
		go func() {
			detector.Detect("10.0.0.11", "test")
			defer wg.Done()
		}()
	}

	wg.Wait()

	actual := detector.Detect("10.0.0.11", "test")
	expected := []string{
		"high ip-user count",
	}

	assert.Equal(t, expected, actual)
}

func TestDetectHighUserCount(t *testing.T) {

	detector := New()

	delta := defaultMaxUserCount
	var wg sync.WaitGroup
	wg.Add(delta)

	for i := 0; i < delta; i++ {
		go func() {
			ip := fmt.Sprintf("10.0.0.%d", i)
			detector.Detect(ip, "test")
			defer wg.Done()
		}()
	}

	wg.Wait()

	actual := detector.Detect("10.0.0.222", "test")
	expected := []string{
		"high user count",
	}

	assert.Equal(t, expected, actual)

}

func TestDetectHighIpUserCount(t *testing.T) {

	detector := New()

	delta := defaultMaxIpOnlyCount
	var wg sync.WaitGroup
	wg.Add(delta)

	for i := 0; i < delta; i++ {
		username := fmt.Sprintf("user%d", i)
		go func() {
			detector.Detect("10.0.0.11", username)
			defer wg.Done()
		}()
	}

	wg.Wait()

	actual := detector.Detect("10.0.0.11", "test")
	expected := []string{
		"high ip count",
	}

	assert.Equal(t, expected, actual)

}
