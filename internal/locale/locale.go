// Package locale shares the wording of the WebKit interface, native menus
// and permission prompts. Russian source phrases are the lookup keys.
package locale

import (
	_ "embed"
	"encoding/json"
	"sort"
	"strings"
	"unicode/utf8"
)

//go:embed strings.json
var dictionary []byte

var labels map[string][2]string
var fragments [2]*strings.Replacer

func init() {
	if err := json.Unmarshal(dictionary, &labels); err != nil {
		panic(err)
	}
	keys := make([]string, 0, len(labels))
	for key := range labels {
		if utf8.RuneCountInString(key) > 1 {
			keys = append(keys, key)
		}
	}
	sort.Slice(keys, func(i, j int) bool { return len(keys[i]) > len(keys[j]) })
	for i := range fragments {
		pairs := make([]string, 0, 2*len(keys))
		for _, k := range keys {
			pairs = append(pairs, k, labels[k][i])
		}
		fragments[i] = strings.NewReplacer(pairs...)
	}
}

func WebJSON() string {
	// Escape script delimiters even if future translations contain markup.
	b, err := json.Marshal(labels)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func Valid(lang string) bool { return lang == "ru" || lang == "fa" || lang == "en" }

func Preferred(tags []string) string {
	for _, tag := range tags {
		tag, _, _ = strings.Cut(strings.ToLower(strings.ReplaceAll(tag, "_", "-")), "-")
		if Valid(tag) {
			return tag
		}
	}
	return "en"
}

func Text(lang, source string) string {
	if lang != "en" && lang != "fa" {
		return source
	}
	i := 0
	if lang == "fa" {
		i = 1
	}
	if v, ok := labels[source]; ok {
		return v[i]
	}
	s := fragments[i].Replace(source)
	if strings.HasSuffix(s, " с") && strings.Contains(source, "Повтор через") {
		s = strings.TrimSuffix(s, " с") + " " + labels["секунд"][i]
	}
	return s
}
