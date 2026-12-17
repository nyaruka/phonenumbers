package regexcache

import (
	"regexp"
	"testing"
)

// forget removes patterns from the package-level cache now and when the test
// ends, so a test that checks a pattern is not cached yet passes on every run,
// not only the first one in the process (as with go test -count=2).
func forget(t *testing.T, patterns ...string) {
	t.Helper()
	remove := func() {
		mu.Lock()
		for _, p := range patterns {
			delete(cache, p)
		}
		mu.Unlock()
	}
	remove()
	t.Cleanup(remove)
}

func TestRegexCacheWrite(t *testing.T) {
	pattern1 := "TestRegexCacheWrite"
	forget(t, pattern1, pattern1+".")
	if _, found1 := read(pattern1); found1 {
		t.Errorf("pattern |%v| is in the cache", pattern1)
	}
	regex1 := For(pattern1)
	cachedRegex1, found1 := read(pattern1)
	if !found1 {
		t.Errorf("pattern |%v| is not in the cache", pattern1)
	}
	if regex1 != cachedRegex1 {
		t.Error("expected the same instance, but got a different one")
	}
	pattern2 := pattern1 + "."
	if _, found2 := read(pattern2); found2 {
		t.Errorf("pattern |%v| is in the cache", pattern2)
	}
}

func TestRegexCacheRead(t *testing.T) {
	pattern1 := "TestRegexCacheRead"
	forget(t, pattern1, pattern1+".")
	if _, found1 := read(pattern1); found1 {
		t.Errorf("pattern |%v| is in the cache", pattern1)
	}
	regex1 := regexp.MustCompile(pattern1)
	write(pattern1, regex1)
	if cachedRegex1 := For(pattern1); cachedRegex1 != regex1 {
		t.Error("expected the same instance, but got a different one")
	}
	cachedRegex1, found1 := read(pattern1)
	if !found1 {
		t.Errorf("pattern |%v| is not in the cache", pattern1)
	}
	if cachedRegex1 != regex1 {
		t.Error("expected the same instance, but got a different one")
	}
	pattern2 := pattern1 + "."
	if _, found2 := read(pattern2); found2 {
		t.Errorf("pattern |%v| is in the cache", pattern2)
	}
}
