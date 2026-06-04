package sources

import (
	"html"
	"regexp"
	"strings"
)

var (
	blockEndRE     = regexp.MustCompile(`(?i)</(?:p|div|h[1-6]|tr|section)>`)
	listItemOpenRE = regexp.MustCompile(`(?i)<li[^>]*>`)
	strongTagRE    = regexp.MustCompile(`(?i)<strong[^>]*>([^<]*)</strong>`)
	brRE           = regexp.MustCompile(`(?i)<br\s*/?>`)
	sectionInlineRE = regexp.MustCompile(`(?i)^(Требования|Обязанности|Условия|Задачи|Что предстоит|Мы предлагаем|Что мы предлагаем|Будет плюсом|От нас|Предлагаем)(\s*:)?\s*$`)
)

func replaceStrongTags(s string) string {
	return strongTagRE.ReplaceAllStringFunc(s, func(m string) string {
		sub := strongTagRE.FindStringSubmatch(m)
		if len(sub) < 2 {
			return ""
		}
		text := strings.TrimSpace(html.UnescapeString(sub[1]))
		if text == "" {
			return ""
		}
		if strings.HasSuffix(text, ":") || sectionInlineRE.MatchString(text) {
			return "\n\n" + text + "\n"
		}
		return text
	})
}

// HTMLToPlainStructured converts vacancy HTML to plain text with paragraphs and bullet lists.
func HTMLToPlainStructured(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	s = listItemOpenRE.ReplaceAllString(s, "\n- ")
	s = replaceStrongTags(s)
	s = blockEndRE.ReplaceAllString(s, "\n")
	s = brRE.ReplaceAllString(s, "\n")
	s = htmlTagRE.ReplaceAllString(s, "")
	s = html.UnescapeString(s)

	var blocks []string
	for line := range strings.SplitSeq(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		blocks = append(blocks, line)
	}
	// <li><p><strong>Text</strong></p></li> can yield "-" and "Text" as separate blocks.
	var merged []string
	for i := 0; i < len(blocks); i++ {
		if (blocks[i] == "-" || blocks[i] == "–") && i+1 < len(blocks) {
			merged = append(merged, "- "+blocks[i+1])
			i++
			continue
		}
		merged = append(merged, blocks[i])
	}
	return strings.TrimSpace(strings.Join(merged, "\n\n"))
}

var (
	hhConditionsStartRE = regexp.MustCompile(`(?i)^(Условия|Условия работы|Мы предлагаем|Что мы предлагаем|Будет плюсом|От нас|Предлагаем|Что предлагаем)(\s|:)`)
)

// SplitHHDescription splits plain text into main body and benefits/conditions block.
func SplitHHDescription(plain string) (description, conditions string) {
	plain = strings.TrimSpace(plain)
	if plain == "" {
		return "", ""
	}
	paras := strings.Split(plain, "\n\n")
	splitAt := -1
	for i, p := range paras {
		t := strings.TrimSpace(p)
		if hhConditionsStartRE.MatchString(t) {
			splitAt = i
			break
		}
	}
	if splitAt < 0 {
		return plain, ""
	}
	description = strings.TrimSpace(strings.Join(paras[:splitAt], "\n\n"))
	conditions = strings.TrimSpace(strings.Join(paras[splitAt:], "\n\n"))
	return description, conditions
}

// ParseHHVacancyHTML converts hh.ru description HTML to structured description + conditions.
func ParseHHVacancyHTML(html string) (description, conditions string) {
	return SplitHHDescription(HTMLToPlainStructured(html))
}
