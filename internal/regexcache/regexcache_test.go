package regexcache

import (
	"regexp"
	"testing"
)

func TestRegexCacheWrite(t *testing.T) {
	pattern1 := "TestRegexCacheWrite"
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

func TestForFullMatch(t *testing.T) {
	re := ForFullMatch("555|1[78]")
	if re.String() != "^(?:555|1[78])$" {
		t.Errorf("unexpected pattern %q", re.String())
	}
	for s, want := range map[string]bool{"555": true, "17": true, "5551": false, "155": false, "": false} {
		if got := re.MatchString(s); got != want {
			t.Errorf("MatchString(%q) = %v, want %v", s, got, want)
		}
	}
	if ForFullMatch("555|1[78]") != re {
		t.Error("expected the same instance, but got a different one")
	}
	if For("555|1[78]") == re {
		t.Error("full-match regex shares a cache entry with the bare pattern")
	}
	if n := testing.AllocsPerRun(100, func() { ForFullMatch("555|1[78]") }); n != 0 {
		t.Errorf("cached lookup allocates %v times", n)
	}
}

func TestForPrefixMatch(t *testing.T) {
	re := ForPrefixMatch("555|1[78]")
	if re.String() != "^(?:555|1[78])" {
		t.Errorf("unexpected pattern %q", re.String())
	}
	for s, want := range map[string]bool{"555": true, "5551": true, "1789": true, "155": false, "0555": false} {
		if got := re.MatchString(s); got != want {
			t.Errorf("MatchString(%q) = %v, want %v", s, got, want)
		}
	}
	if ForPrefixMatch("555|1[78]") != re || ForFullMatch("555|1[78]") == re {
		t.Error("prefix-match regex is not cached on its own")
	}
	if n := testing.AllocsPerRun(100, func() { ForPrefixMatch("555|1[78]") }); n != 0 {
		t.Errorf("cached lookup allocates %v times", n)
	}
}
