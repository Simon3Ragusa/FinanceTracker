// Package i18n holds the user-facing texts of the backend (errors, chat messages, Excel sheets)
// in every supported language. The app has a single user, so the language is a process-wide setting.
package i18n

import (
	"fmt"
	"strings"
	"sync/atomic"
)

const (
	Italian = "it"
	English = "en"
)

// Languages lists the supported languages, in the order shown to the user.
var Languages = []string{Italian, English}

var current atomic.Value

func init() { current.Store(Italian) }

// Normalize maps any locale ("en-US", "it_IT.UTF-8", "") to a supported language (Italian if unknown).
func Normalize(locale string) string {
	l := strings.ToLower(strings.TrimSpace(locale))
	if strings.HasPrefix(l, English) {
		return English
	}
	return Italian
}

// Set changes the current language.
func Set(lang string) { current.Store(Normalize(lang)) }

// Lang is the current language.
func Lang() string { return current.Load().(string) }

// index of the text for lang in a catalog entry.
func index(lang string) int {
	if lang == English {
		return 1
	}
	return 0
}

// T returns the text for key in the current language, formatted with args (fmt.Sprintf) if any.
func T(key string, args ...any) string { return In(Lang(), key, args...) }

// In is T for an explicit language.
func In(lang, key string, args ...any) string {
	e, ok := catalog[key]
	if !ok {
		return key // a missing key is visible, never a crash (TestCatalog catches it)
	}
	s := e[index(lang)]
	if len(args) > 0 {
		return fmt.Sprintf(s, args...)
	}
	return s
}

// All returns the text for key in every language (e.g. to recognise a sheet name written in any of them).
func All(key string) []string {
	e := catalog[key]
	return []string{e[0], e[1]}
}

// Error is an error whose message follows the current language. Being a pointer, it works with errors.Is.
type Error struct{ key string }

func (e *Error) Error() string { return T(e.key) }

// Err creates a translatable error for sentinel values (var ErrX = i18n.Err(<key>)).
func Err(key string) *Error { return &Error{key} }

// Errorf is fmt.Errorf with the format taken from the catalog (supports %w).
func Errorf(key string, args ...any) error { return fmt.Errorf(T(key), args...) }
