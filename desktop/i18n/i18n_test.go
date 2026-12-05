package i18n

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var verbo = regexp.MustCompile(`%[-+#0-9.]*[a-zA-Z%]`)

// every text exists in both languages, with the same formatting verbs in the same order
func TestCatalog(t *testing.T) {
	for k, e := range catalog {
		if strings.TrimSpace(e[0]) == "" || strings.TrimSpace(e[1]) == "" {
			t.Errorf("%s: missing translation %q", k, e)
			continue
		}
		if a, b := verbo.FindAllString(e[0], -1), verbo.FindAllString(e[1], -1); strings.Join(a, " ") != strings.Join(b, " ") {
			t.Errorf("%s: verbs differ: it %v, en %v", k, a, b)
		}
	}
}

var uso = regexp.MustCompile(`i18n\.(?:T|In|Err|Errorf|All)\((?:[a-zA-Z.]+, )?"([^"]+)"[,)]`)

// every key used in the Go code exists in the catalog
func TestKeysUsed(t *testing.T) {
	filepath.Walk("..", func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() && (info.Name() == "node_modules" || info.Name() == "frontend") {
			return filepath.SkipDir
		}
		if !strings.HasSuffix(p, ".go") {
			return nil
		}
		b, _ := os.ReadFile(p)
		for _, m := range uso.FindAllStringSubmatch(string(b), -1) {
			if _, ok := catalog[m[1]]; !ok {
				t.Errorf("%s: unknown key %q", p, m[1])
			}
		}
		return nil
	})
}

func TestNormalize(t *testing.T) {
	for in, out := range map[string]string{"en-US": English, "EN": English, "it_IT.UTF-8": Italian, "": Italian, "fr": Italian} {
		if Normalize(in) != out {
			t.Errorf("Normalize(%q) = %q", in, Normalize(in))
		}
	}
}
