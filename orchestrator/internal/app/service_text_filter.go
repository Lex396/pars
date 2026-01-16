package app

import (
	"context"
	sharedStorage "parser/shared/storage"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

var reSplitCols = regexp.MustCompile(`\s{2,}`)

func (s *Service) FilterText(ctx context.Context, raw string) (sorted []map[string]string, processed []map[string]string, err error) {
	lines := splitLines(raw)

	st := sharedStorage.NewDBStorage(s.db)

	engineCache := make(map[string]string, 256)

	lookupCached := func(source string) string {
		if v, ok := engineCache[source]; ok {
			return v
		}

		code, err := st.GetEngineCode(source)
		if err != nil || strings.TrimSpace(code) == "" {
			code = "N/A"
		}

		engineCache[source] = code
		return code
	}

	processedData := make([]map[string]string, 0, len(lines))
	sortedData := make(map[string][]string)

	for _, line := range lines {
		cols := strings.Split(line, "\t")
		if len(cols) < 2 {
			cols = reSplitCols.Split(line, -1)
		}
		if len(cols) < 2 {
			continue
		}

		model := strings.TrimSpace(cols[0])
		modification := strings.TrimSpace(cols[1])
		if model == "" || modification == "" {
			continue
		}

		modif := extractModif(modification)
		body := extractBody(model)
		source := body + modif

		engineCode := lookupCached(source)

		processedData = append(processedData, map[string]string{
			"Модель":        model,
			"Модификация":   modification,
			"Модиф":         modif,
			"Кузов":         body,
			"Источник":      source,
			"Код двигателя": engineCode,
		})

		if engineCode == "N/A" {
			continue
		}

		validCodes := filterEngineCodes(engineCode, modification)
		for _, code := range validCodes {
			if code == "" {
				continue
			}
			sortedData[code] = appendUnique(sortedData[code], body)
		}
	}

	keys := make([]string, 0, len(sortedData))
	for k := range sortedData {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	sortedList := make([]map[string]string, 0, len(keys))
	for _, code := range keys {
		sortedList = append(sortedList, map[string]string{
			"Код двигателя": code,
			"Кузова":        strings.Join(sortedData[code], " "),
		})
	}

	return sortedList, processedData, nil
}

func (s *Service) lookupEngineCode(ctx context.Context, identification string) (string, error) {
	st := sharedStorage.NewDBStorage(s.db)
	return st.GetEngineCode(identification)
}

func splitLines(raw string) []string {
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	raw = strings.ReplaceAll(raw, "\r", "\n")
	in := strings.Split(raw, "\n")
	out := make([]string, 0, len(in))
	for _, l := range in {
		l = strings.TrimSpace(l)
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}

func appendUnique(slice []string, item string) []string {
	for _, v := range slice {
		if v == item {
			return slice
		}
	}
	return append(slice, item)
}

func extractModif(modification string) string {
	parts := strings.Fields(modification)
	if len(parts) > 1 && unicode.IsDigit(rune(parts[0][0])) {
		return parts[0]
	}
	if len(parts) > 1 && unicode.IsLetter(rune(parts[0][0])) {
		return parts[1]
	}
	return modification
}

func extractBody(model string) string {
	parts := strings.Fields(model)
	if len(parts) > 1 {
		return parts[1]
	}
	if len(parts) == 1 {
		return parts[0]
	}
	return ""
}

func filterEngineCodes(engineCode, modification string) []string {
	parts := strings.Fields(modification)
	if len(parts) > 1 {
		lastWord := parts[len(parts)-1]
		if prefix := extractPrefix(lastWord); prefix != "" {
			return filterByPrefix(engineCode, prefix)
		}
	}
	return strings.Fields(engineCode)
}

func extractPrefix(word string) string {
	if len(word) == 3 && unicode.IsLetter(rune(word[0])) && unicode.IsDigit(rune(word[1])) && unicode.IsDigit(rune(word[2])) {
		return word
	}
	if len(word) == 4 && unicode.IsLetter(rune(word[0])) && unicode.IsDigit(rune(word[1])) && unicode.IsDigit(rune(word[2])) && unicode.IsLetter(rune(word[3])) {
		return word[:3]
	}
	return ""
}

func filterByPrefix(engineCode, prefix string) []string {
	words := strings.Fields(engineCode)
	var result []string
	for _, w := range words {
		if strings.HasPrefix(w, prefix) {
			result = append(result, w)
		}
	}
	return result
}
