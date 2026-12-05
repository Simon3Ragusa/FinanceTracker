package i18n

// catalog: key -> {Italian, English}. Each area of the app adds its texts in its own file (texts_*.go).
var catalog = map[string][2]string{}

func add(m map[string][2]string) {
	for k, v := range m {
		if _, dup := catalog[k]; dup {
			panic("i18n: duplicate key " + k)
		}
		catalog[k] = v
	}
}

// Keys lists every key (for tests).
func Keys() []string {
	out := make([]string, 0, len(catalog))
	for k := range catalog {
		out = append(out, k)
	}
	return out
}

// Has: the key exists in the catalog.
func Has(key string) bool { _, ok := catalog[key]; return ok }
