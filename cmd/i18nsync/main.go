// i18nsync walks Go and templ source files, extracts every i18n.T and i18n.N
// key, and appends missing entries to locale YAML files.
//
// i18n.T keys are written as-is (flat or namespaced).
// i18n.N keys are written with one/other plural structure.
//
// Usage:
//
//	go run ./cmd/i18nsync
//	go run ./cmd/i18nsync -src . -locales locales/ -dry-run
//	go run ./cmd/i18nsync -check    # CI validation: fail on keys missing from a locale
//	go run ./cmd/i18nsync -allow-fallback   # allow keyToLabel fallback on Ollama failure
//
//go:generate go run ./cmd/i18nsync
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

var (
	tKeyRe = regexp.MustCompile(`i18n\.T\(\s*ctx\s*,\s*"([^"]+)"`)
	nKeyRe = regexp.MustCompile(`i18n\.N\(\s*ctx\s*,\s*"([^"]+)"`)
	// Keys passed to the shared text components: Strong and Span take the
	// translation key as the first argument; Link takes href first, key second.
	textKeyRe = regexp.MustCompile(`\btext\.(?:Strong|Span)\(\s*"([^"]+)"`)
	// text.Link call shape: href literal first, translation key second.
	textLinkKeyRe = regexp.MustCompile(`\btext\.Link\(\s*"[^"]*"\s*,\s*"([^"]+)"`)
)

type keySet struct {
	singular map[string]struct{} // i18n.T keys
	plural   map[string]struct{} // i18n.N keys
}

func newKeySet() keySet {
	return keySet{
		singular: map[string]struct{}{},
		plural:   map[string]struct{}{},
	}
}

// missingEntry holds the English text for each missing key. For plural keys,
// the English one/other structure is stored in plural rather than value.
type missingEntry struct {
	key     string            // local key (e.g. "webhooksSubtitle")
	fullKey string            // full namespaced key (e.g. "profile.webhooksSubtitle")
	value   string            // English source text (singular)
	plural  map[string]string // English one/other structure (plural)
}

// localeRaw holds the parsed root map and classified keys from a locale YAML file.
type localeRaw struct {
	code     string         // e.g. "es", "en"
	root     map[string]any // the inner map under the locale key
	singular map[string]struct{}
	plural   map[string]struct{}
}

func main() {
	srcDir := flag.String("src", ".", "root directory to scan")
	locDir := flag.String("locales", "internal/i18n/locales", "directory containing locale YAML files")
	dryRun := flag.Bool("dry-run", false, "print changes without writing files")
	check := flag.Bool("check", false, "verify every locale defines all English keys; exit non-zero on missing keys")
	flag.Parse()

	locales, _ := filepath.Glob(filepath.Join(*locDir, "*.yaml"))
	if len(locales) == 0 {
		locales, _ = filepath.Glob(filepath.Join(*locDir, "*.yml"))
	}
	if len(locales) == 0 {
		fatalf("no YAML files found in %s\n", *locDir)
	}

	// Determine the source locale path (en.yaml).
	sourcePath := filepath.Join(*locDir, "en.yaml")

	if *check {
		os.Exit(checkLocales(sourcePath, locales))
	}

	keys, err := extractKeys(*srcDir)
	if err != nil {
		fatalf("scan error: %v\n", err)
	}
	fmt.Printf("found %d singular and %d plural keys\n", len(keys.singular), len(keys.plural))

	sourceLocale, err := parseLocaleRaw(sourcePath)
	if err != nil {
		logf("warning: could not load source locale %s: %v", sourcePath, err)
		sourceLocale = &localeRaw{root: make(map[string]any), singular: map[string]struct{}{}}
	}

	for _, path := range locales {
		if err := syncFile(path, sourceLocale, keys, *dryRun); err != nil {
			fatalf("error syncing %s: %v\n", path, err)
		}
	}
}

func extractKeys(root string) (keySet, error) {
	ks := newKeySet()

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if name != "." && (strings.HasPrefix(name, ".") || name == "vendor") {
				return filepath.SkipDir
			}
			return nil
		}
		ext := filepath.Ext(path)
		switch {
		case ext == ".templ":
			// scan templ source files
		case ext == ".go" && !strings.HasSuffix(path, "_templ.go") && !strings.HasSuffix(path, "_test.go"):
			// scan Go files, but skip templ-generated and test files
		default:
			return nil
		}
		return scanFile(path, ks)
	})
	return ks, err
}

func scanFile(path string, ks keySet) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		for _, m := range tKeyRe.FindAllStringSubmatch(line, -1) {
			ks.singular[m[1]] = struct{}{}
		}
		for _, m := range nKeyRe.FindAllStringSubmatch(line, -1) {
			ks.plural[m[1]] = struct{}{}
		}
		for _, m := range textKeyRe.FindAllStringSubmatch(line, -1) {
			ks.singular[m[1]] = struct{}{}
		}
		for _, m := range textLinkKeyRe.FindAllStringSubmatch(line, -1) {
			ks.singular[m[1]] = struct{}{}
		}
	}
	return scanner.Err()
}

// ============================================
// YAML sync
// ============================================

var pluralSubkeys = map[string]bool{
	"one": true, "other": true, "zero": true,
	"two": true, "few": true, "many": true,
}

// coerceYAML converts map[interface{}]any values from yaml.v3 into map[string]any
// so we can work with string keys.
func coerceYAML(v any) any {
	switch val := v.(type) {
	case map[interface{}]any:
		m := make(map[string]any, len(val))
		for k, v := range val {
			m[fmt.Sprintf("%v", k)] = coerceYAML(v)
		}
		return m
	case []any:
		out := make([]any, len(val))
		for i, v := range val {
			out[i] = coerceYAML(v)
		}
		return out
	default:
		return v
	}
}

// parseLocaleRaw reads a locale YAML file and returns the inner map (for merging)
// along with the classified singular/plural keys.
func parseLocaleRaw(path string) (*localeRaw, error) {
	data := &localeRaw{
		root:     make(map[string]any),
		singular: make(map[string]struct{}),
		plural:   make(map[string]struct{}),
	}

	bytes, err := os.ReadFile(path)
	if err != nil {
		return data, err
	}

	var raw any
	if err := yaml.Unmarshal(bytes, &raw); err != nil {
		return data, err
	}

	// The YAML root is a map with one key: the locale code (e.g. "es", "pt").
	m, ok := raw.(map[string]any)
	if !ok {
		return data, fmt.Errorf("unexpected YAML structure in %s", path)
	}

	// Get the locale root (should be the only key).
	for code, v := range m {
		localeRoot := coerceYAML(v)
		root, ok := localeRoot.(map[string]any)
		if !ok {
			return data, fmt.Errorf("unexpected locale root type in %s", path)
		}
		data.code = code
		data.root = root
		traverseNode(root, "", pluralSubkeys, data.singular, data.plural)
	}

	return data, nil
}

// setNestedValue sets a value in a nested map structure using a dotted key
// like "about.heading.lead", creating intermediate maps as needed.
func setNestedValue(root map[string]any, key string, val any) {
	parts := strings.Split(key, ".")
	node := root
	for i, p := range parts {
		if i == len(parts)-1 {
			node[p] = val
			return
		}
		if next, ok := node[p].(map[string]any); ok {
			node = next
		} else {
			next := make(map[string]any)
			node[p] = next
			node = next
		}
	}
}

// getNestedValue looks up a dotted key like "profile.title" in a nested map structure.
func getNestedValue(root map[string]any, key string) any {
	parts := strings.Split(key, ".")
	node := root
	for i, p := range parts {
		val, ok := node[p]
		if !ok {
			return nil
		}
		if i == len(parts)-1 {
			return val
		}
		if next, ok := val.(map[string]any); ok {
			node = next
		} else {
			return nil
		}
	}
	return nil
}

// traverseNode recursively processes a YAML map node, classifying keys as singular or plural.
func traverseNode(node map[string]any, prefix string, pluralSubkeys map[string]bool, singular, plural map[string]struct{}) {
	for k, v := range node {
		fullKey := k
		if prefix != "" {
			fullKey = prefix + "." + k
		}

		switch val := v.(type) {
		case string:
			singular[fullKey] = struct{}{}
		case map[string]any:
			// Check if this block is plural (has plural sub-keys).
			isPlural := false
			for subKey := range val {
				if pluralSubkeys[subKey] {
					isPlural = true
					break
				}
			}
			if isPlural {
				plural[fullKey] = struct{}{}
			} else {
				singular[fullKey] = struct{}{}
				traverseNode(val, fullKey, pluralSubkeys, singular, plural)
			}
		}
	}
}

func syncFile(path string, sourceLocale *localeRaw, keys keySet, dryRun bool) error {
	existing, err := parseLocaleRaw(path)
	if err != nil {
		return err
	}

	// Collect missing entries with their English source values. Singular keys
	// store their English text; plural keys store the English one/other
	// structure. Storing usable values keeps the structured YAML valid even
	// before a real translation is produced.
	var missingEntries []missingEntry
	var pluralEntries []missingEntry
	var missingSingular, missingPlural, skipped []string
	for k := range keys.singular {
		if _, ok := existing.singular[k]; !ok {
			srcVal := getNestedValue(sourceLocale.root, k)
			if srcVal == nil {
				skipped = append(skipped, k)
				continue
			}
			missingSingular = append(missingSingular, k)
			e := missingEntry{key: k, fullKey: k}
			if srcStr, ok := srcVal.(string); ok {
				e.value = srcStr
			} else if m := toPluralMap(srcVal); len(m) > 0 {
				e.plural = m
			}
			missingEntries = append(missingEntries, e)
		}
	}
	for k := range keys.plural {
		if _, ok := existing.plural[k]; !ok {
			var m map[string]string
			if srcVal := getNestedValue(sourceLocale.root, k); srcVal != nil {
				m = toPluralMap(srcVal)
			}
			if len(m) == 0 {
				skipped = append(skipped, k)
				continue
			}
			missingPlural = append(missingPlural, k)
			pluralEntries = append(pluralEntries, missingEntry{key: k, fullKey: k, plural: m})
		}
	}
	sort.Strings(missingSingular)
	sort.Strings(missingPlural)
	sort.Strings(skipped)

	for _, k := range skipped {
		logf("warning: %s: key %q has no English source value; skipped, nothing written", filepath.Base(path), k)
	}

	total := len(missingSingular) + len(missingPlural)
	if total == 0 {
		fmt.Printf("%s: up to date\n", path)
		return nil
	}

	// Determine target language from filename.
	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	targetLang := strings.ToLower(base) // "es", "pt", etc.
	isEnglish := targetLang == "en"

	// Try Ollama translation for non-English locales.
	// When Ollama is unavailable or fails, fall back to English translations
	// stored as structured placeholders in the YAML files.
	var translations map[string]string
	if !isEnglish && !dryRun {
		client := NewOllamaClient()
		if client.isOllamaAvailable(context.Background()) {
			translations, err = client.Translate(context.Background(), missingEntries, targetLang)
			if err != nil {
				logf("warning: Ollama translation failed for %s: %v — falling back to English", path, err)
				translations = nil
			}
		} else {
			logf("warning: Ollama not available at %s — falling back to English for %s", client.BaseURL, path)
		}
	}

	fmt.Printf("%s: adding %d missing keys:\n", path, total)
	for _, k := range missingSingular {
		fmt.Printf("     + %s\n", k)
	}
	for _, k := range missingPlural {
		fmt.Printf("     + %s (plural)\n", k)
	}

	if dryRun {
		return nil
	}

	// Singular keys: group by namespace, write flat keys then grouped.
	singularGrouped := map[string][]missingEntry{}
	for _, e := range missingEntries {
		if strings.Contains(e.key, ".") {
			ns := strings.Split(e.key, ".")[0]
			_, local, _ := strings.Cut(e.key, ".")
			e.key = local
			singularGrouped[ns] = append(singularGrouped[ns], e)
		} else {
			singularGrouped[""] = append(singularGrouped[""], e)
		}
	}

	// Write flat keys.
	for _, e := range singularGrouped[""] {
		val := resolveValue(e, translations)
		existing.root[e.key] = val
	}
	for _, ns := range sortedNonEmpty(singularGrouped) {
		for _, e := range singularGrouped[ns] {
			val := resolveValue(e, translations)
			setNestedValue(existing.root, ns+"."+e.key, val)
		}
	}

	// Plural: prefer the English one/other structure stored in the source
	// locale; synthesize a label only when no English entry exists.
	for _, e := range pluralEntries {
		if len(e.plural) > 0 {
			existing.root[e.key] = e.plural
			continue
		}
		label := keyToLabel(e.key)
		existing.root[e.key] = map[string]string{
			"one":   fmt.Sprintf("%%{count} %s", label),
			"other": fmt.Sprintf("%%{count} %ss", label),
		}
	}

	merged, err := yaml.Marshal(map[string]any{existing.code: existing.root})
	if err != nil {
		return fmt.Errorf("marshal merged locale: %w", err)
	}

	return os.WriteFile(path, merged, 0o644)
}

// resolveValue returns the translated value for an entry. It first tries an
// explicit translation, then the English text stored as a structured
// placeholder (missingEntry.value / .plural), and finally synthesizes a label.
func resolveValue(e missingEntry, translations map[string]string) string {
	if translations != nil {
		// Try local key first, then full namespaced key (LLMs may return either).
		for _, key := range func() []string {
			if e.fullKey != "" && e.fullKey != e.key {
				return []string{e.key, e.fullKey}
			}
			return []string{e.key}
		}() {
			if t, ok := translations[key]; ok {
				return t
			}
			// Case-insensitive lookup (LLMs often lowercase keys).
			for k, t := range translations {
				if strings.EqualFold(k, key) {
					return t
				}
			}
		}
	}

	// Fall back to the English translation stored as a structured placeholder.
	if e.value != "" {
		return e.value
	}

	logf("warning: key %q has no translation and no English source", e.key)
	return keyToLabel(e.key)
}

// checkLocales verifies that every non-English locale defines all keys present
// in the English source locale, printing any missing keys per locale file.
// It returns a process exit code: 1 when any locale is missing keys, 0
// otherwise. This is the mode CI runs to fail on missing translations.
func checkLocales(sourcePath string, locales []string) int {
	failed := false
	for _, path := range locales {
		if filepath.Base(path) == filepath.Base(sourcePath) {
			continue
		}
		missing, err := validateEnglishFallback(sourcePath, path)
		if err != nil {
			fatalf("error validating %s: %v\n", path, err)
		}
		if len(missing) > 0 {
			failed = true
			fmt.Printf("%s: %d keys missing compared to English:\n", path, len(missing))
			for _, k := range missing {
				fmt.Printf("     - %s\n", k)
			}
		}
	}
	if failed {
		fmt.Fprintln(os.Stderr, "i18n check failed: some locales are missing keys present in English")
		return 1
	}
	fmt.Println("i18n check passed: all locales define every English key")
	return 0
}

// validateEnglishFallback checks that all keys present in the source locale
// (English) are also present in the target locale, either with a real
// translation or with an English placeholder value. It returns the missing
// keys (keys in English but not in the target locale) sorted alphabetically,
// for deterministic reporting.
//
// This is used by CI to verify that no translations are silently missing.
func validateEnglishFallback(sourcePath, targetPath string) ([]string, error) {
	sourceLocale, err := parseLocaleRaw(sourcePath)
	if err != nil {
		return nil, fmt.Errorf("parse source locale %s: %w", sourcePath, err)
	}

	targetLocale, err := parseLocaleRaw(targetPath)
	if err != nil {
		return nil, fmt.Errorf("parse target locale %s: %w", targetPath, err)
	}

	var missing []string

	// Check singular keys.
	for k := range sourceLocale.singular {
		if _, ok := targetLocale.singular[k]; !ok {
			missing = append(missing, k)
		}
	}

	// Check plural keys.
	for k := range sourceLocale.plural {
		if _, ok := targetLocale.plural[k]; !ok {
			missing = append(missing, k)
		}
	}

	sort.Strings(missing)
	return missing, nil
}

// ============================================
// Helpers
// ============================================

var splitUpperRe = regexp.MustCompile(`[A-Z][a-z]*`)

// keyToLabel converts a CamelCase key to a lowercase label.
// "ShowProjects" → "show projects"
func keyToLabel(key string) string {
	// Use only the local part if namespaced.
	_, local, hasNs := strings.Cut(key, ".")
	if hasNs {
		key = local
	}
	words := splitUpperRe.FindAllString(key, -1)
	if len(words) == 0 {
		return strings.ToLower(key)
	}
	return strings.ToLower(strings.Join(words, " "))
}

// toPluralMap normalizes a parsed YAML plural block (map[interface{}]any or
// map[string]any, as produced by yaml.v3) into a plain map keyed by the
// one/other/etc. form.
func toPluralMap(v any) map[string]string {
	out := make(map[string]string)
	switch m := v.(type) {
	case map[string]any:
		for sk, sv := range m {
			out[sk] = fmt.Sprintf("%v", sv)
		}
	case map[interface{}]any:
		for sk, sv := range m {
			out[fmt.Sprintf("%v", sk)] = fmt.Sprintf("%v", sv)
		}
	}
	return out
}

func sortedNonEmpty(m map[string][]missingEntry) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		if k != "" {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format, args...)
	os.Exit(1)
}
