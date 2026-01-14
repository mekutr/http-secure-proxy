package bruteforce

import (
	"fmt"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDetectHighIpToken(t *testing.T) {
	detector := New()

	delta := defaultMaxIpTokenCount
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
		"high ip-token count",
	}

	assert.Equal(t, expected, actual)
}

func TestDetectHighTokenCount(t *testing.T) {

	detector := New()

	delta := defaultMaxTokenOnlyCount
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
		"high token count",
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
