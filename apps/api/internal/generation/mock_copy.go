package generation

import (
	"hash/fnv"
	"regexp"
	"strings"
	"unicode"
)

var (
	parenListPattern = regexp.MustCompile(`\(([^)]+)\)`)
	leadListPattern  = regexp.MustCompile(`(?i)\b(?:with|including|featuring|like|such as|covering|offers?|has)\s+(.+)$`)
	colonListPattern = regexp.MustCompile(`:\s*(.+)$`)
	listSplit        = regexp.MustCompile(`\s*(?:,|;|\band\b|\bor\b|&)\s*`)
	articlePattern   = regexp.MustCompile(`(?i)^(?:a|an|the|some|three|two|four|its|their)\s+`)
)

// applyPromptCopy writes the prompt into the page where it belongs: the
// description becomes the hero subtitle and named capabilities become feature
// cards. The headline comes from the product name, never from the raw prompt.
func applyPromptCopy(spec Spec, kind, name, prompt string) Spec {
	description := promptDescription(prompt)
	hero := firstSection(spec, "/", "hero")
	if hero != nil && description != "" {
		hero.Subtitle = description
		if kind == "landing" {
			hero.Title = landingHeadline(name, prompt)
		}
	}

	if features := firstSection(spec, "/", "features"); features != nil {
		names := featureNames(prompt)
		if len(names) > maxFeatureCards {
			names = names[:maxFeatureCards]
		}
		for i, title := range names {
			if i >= len(features.Items) {
				features.Items = append(features.Items, Item{})
			}
			features.Items[i].Title = title
			features.Items[i].Description = featureBlurb(i, title, name)
		}
	}
	return spec
}

// promptDescription is the first sentence of the prompt with any "Build a
// landing page for" instruction removed, or "" when too little is left.
func promptDescription(prompt string) string {
	text := promptSentence(promptBody(prompt))
	if subject := promptSubject(prompt); subject != "" {
		text = subject
	}
	text = strings.TrimSpace(text)
	if len(strings.Fields(text)) < 4 {
		return ""
	}
	runes := []rune(text)
	runes[0] = unicode.ToUpper(runes[0])
	out := string(runes)
	if !strings.ContainsAny(out[len(out)-1:], ".!?") {
		out += "."
	}
	return out
}

var landingHeadlines = []string{
	"%s keeps the work moving",
	"Meet %s",
	"%s, minus the busywork",
	"Do your best work with %s",
	"%s makes it simple",
}

// landingHeadline picks one of a few headline shapes for the product, stable
// for a given prompt so regenerating the same prompt gives the same page.
func landingHeadline(name, prompt string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(strings.ToLower(strings.TrimSpace(promptBody(prompt)))))
	shape := landingHeadlines[int(h.Sum32()%uint32(len(landingHeadlines)))]
	return strings.Replace(shape, "%s", name, 1)
}

// featureNames finds a short list of capabilities in the prompt: a
// parenthesized list "(capture, link, cite)" or a trailing list "with
// capture, search, and sharing". Every entry must be a short phrase.
func featureNames(prompt string) []string {
	body := promptBody(prompt)
	candidates := []string{}
	for _, match := range parenListPattern.FindAllStringSubmatch(body, -1) {
		candidates = append(candidates, match[1])
	}
	for _, sentence := range splitSentences(body) {
		if match := colonListPattern.FindStringSubmatch(sentence); match != nil {
			candidates = append(candidates, match[1])
		}
		if match := leadListPattern.FindStringSubmatch(sentence); match != nil {
			candidates = append(candidates, match[1])
		}
	}
	for _, candidate := range candidates {
		if names := shortList(candidate); len(names) >= 2 {
			return names
		}
	}
	return nil
}

func shortList(text string) []string {
	text = strings.TrimRight(strings.TrimSpace(text), ".!?")
	if !strings.Contains(text, ",") && !regexp.MustCompile(`(?i)\band\b`).MatchString(text) {
		return nil
	}
	parts := listSplit.Split(text, -1)
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(articlePattern.ReplaceAllString(strings.TrimSpace(part), ""))
		if part == "" {
			continue
		}
		if len(strings.Fields(part)) > maxFeatureTitleWords {
			return nil
		}
		runes := []rune(part)
		runes[0] = unicode.ToUpper(runes[0])
		out = append(out, string(runes))
	}
	return out
}

func splitSentences(text string) []string {
	return regexp.MustCompile(`[.!?]\s+`).Split(text, -1)
}

var featureBlurbs = []string{
	"%s that works the way you already do, built right into %s.",
	"%s without juggling extra tools. It all lives in %s.",
	"%s that stays out of your way until the moment you need it.",
}

func featureBlurb(index int, title, name string) string {
	shape := featureBlurbs[index%len(featureBlurbs)]
	out := strings.Replace(shape, "%s", title, 1)
	return strings.Replace(out, "%s", name, 1)
}

// firstSection returns a pointer to the first section of a type on a route,
// so callers can edit it in place.
func firstSection(spec Spec, route, sectionType string) *Section {
	for i := range spec.Pages {
		if spec.Pages[i].Route != route {
			continue
		}
		for j := range spec.Pages[i].Sections {
			if spec.Pages[i].Sections[j].Type == sectionType {
				return &spec.Pages[i].Sections[j]
			}
		}
	}
	return nil
}
