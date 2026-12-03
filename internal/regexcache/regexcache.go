// Port of java/libphonenumber/src/com/google/i18n/phonenumbers/internal/RegexCache.java.

// Package regexcache caches compiled regular expressions keyed by their pattern
// string, so the libphonenumber port avoids recompiling the same
// metadata-derived patterns on every call.
package regexcache

import (
	"regexp"
	"sync"
)

var (
	// cache holds frequently used region-specific regular expressions. The
	// initial capacity is set to 100 as this seems to be an optimal value for
	// Android, based on performance measurements.
	cache = make(map[string]*regexp.Regexp)
	mu    sync.RWMutex
)

func read(pattern string) (*regexp.Regexp, bool) {
	mu.RLock()
	v, ok := cache[pattern]
	mu.RUnlock()
	return v, ok
}

func write(pattern string, value *regexp.Regexp) {
	mu.Lock()
	cache[pattern] = value
	mu.Unlock()
}

// For returns the compiled regexp for pattern, compiling and caching it on first
// use. It panics if pattern is not a valid regular expression.
func For(pattern string) *regexp.Regexp {
	regex, found := read(pattern)
	if !found {
		regex = regexp.MustCompile(pattern)
		write(pattern, regex)
	}
	return regex
}

// anchoredKey identifies a pattern wrapped as "^(?:" + pattern + suffix.
// Looking it up does not build the wrapped string, so a cache hit does not
// allocate even for the multi-kilobyte national number patterns.
type anchoredKey struct {
	pattern string
	suffix  string
}

var anchored sync.Map // anchoredKey -> *regexp.Regexp

func forAnchored(pattern, suffix string) *regexp.Regexp {
	key := anchoredKey{pattern, suffix}
	if regex, ok := anchored.Load(key); ok {
		return regex.(*regexp.Regexp)
	}
	regex, _ := anchored.LoadOrStore(key, regexp.MustCompile("^(?:"+pattern+suffix))
	return regex.(*regexp.Regexp)
}

// ForFullMatch returns the cached regex for "^(?:" + pattern + ")$", which
// matches a whole string against pattern.
func ForFullMatch(pattern string) *regexp.Regexp { return forAnchored(pattern, ")$") }

// ForPrefixMatch returns the cached regex for "^(?:" + pattern + ")", which
// matches pattern at the start of a string.
func ForPrefixMatch(pattern string) *regexp.Regexp { return forAnchored(pattern, ")") }
