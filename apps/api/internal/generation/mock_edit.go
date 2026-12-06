package generation

import (
	"context"
	"regexp"
	"strings"
)

// The mock cannot understand free-form language, so edits are a fixed set of
// patterns. Anything else fails with a message that lists what does work.

var (
	quotedTarget   = regexp.MustCompile(`(?i)\bto\s+["“']([^"”']+)["”']`)
	quotedSource   = regexp.MustCompile(`(?i)\bfrom\s+["“']([^"”']+)["”']`)
	bareTarget     = regexp.MustCompile(`(?i)\b(?:to|as)\s+([\p{L}\p{N}][\p{L}\p{N}'&.-]*(?:\s+[\p{L}\p{N}][\p{L}\p{N}'&.-]*){0,2})\s*[.!]?\s*(?:simply|please|instead)?\s*[.!]?$`)
	renameWords    = regexp.MustCompile(`(?i)\b(rename|re-name|brand name|product name|company name|change the name|name it|call it|call this|called)\b|\bname\b`)
	headlineWords  = regexp.MustCompile(`(?i)\b(headline|heading|hero title|main title|title)\b`)
	subtitleWords  = regexp.MustCompile(`(?i)\b(subtitle|subheading|sub-heading|tagline|hero text|description)\b`)
	buttonWords    = regexp.MustCompile(`(?i)\b(button|cta text|cta label|call to action text)\b`)
	removeVerbs    = `(?:remove|delete|drop|hide|get rid of|take out|without|no more|lose)`
	addVerbs       = `(?:add|include|insert|put|show|bring back|i want|we need|needs?)`
	darkWords      = regexp.MustCompile(`(?i)\b(dark|darker|night|black background)\b`)
	darkBarOnly    = regexp.MustCompile(`(?i)\bdark\s+(bar|nav|navbar|header|top bar)\b`)
	lightWords     = regexp.MustCompile(`(?i)\b(light|lighter|white background|bright)\b`)
	heroSplit      = regexp.MustCompile(`(?i)\b(split hero|hero split|side by side|two columns?)\b`)
	heroCentered   = regexp.MustCompile(`(?i)\b(center|centre|centered|centred)\b`)
	heroStatement  = regexp.MustCompile(`(?i)\b(statement|left aligned|left-aligned)\b`)
	featuresBento  = regexp.MustCompile(`(?i)\bbento\b`)
	featuresList   = regexp.MustCompile(`(?i)\b(as a list|list layout|list of features)\b`)
	featuresCards  = regexp.MustCompile(`(?i)\b(as cards|card layout|feature cards)\b`)
	sectionAliases = map[string]string{
		"testimonials": "testimonials", "testimonial": "testimonials", "reviews": "testimonials", "quotes": "testimonials", "social proof": "testimonials",
		"faq": "faq", "faqs": "faq", "questions": "faq",
		"stats": "stats", "statistics": "stats", "metrics": "stats", "numbers": "stats",
		"pricing": "pricing", "plans": "pricing", "prices": "pricing",
		"signup": "signup", "sign up": "signup", "sign-up": "signup", "form": "signup", "signup form": "signup",
		"cta": "cta", "call to action": "cta", "banner": "cta",
		"footer": "footer",
	}
)

// EditSpec applies a follow-up instruction to an existing design.
func (Mock) EditSpec(_ context.Context, projectName string, base Spec, instruction string) (Spec, error) {
	spec := cloneSpec(base)
	body := promptBody(instruction)
	text := strings.ToLower(instruction)
	changed := false

	name := spec.Project.Name
	if name == "" {
		name = projectName
	}

	switch {
	case buttonWords.MatchString(body):
		if target := editTarget(body); target != "" {
			if hero := firstSection(spec, "/", "hero"); hero != nil {
				hero.PrimaryLabel = clip(target, 40)
				changed = true
			}
		}
	case subtitleWords.MatchString(body):
		if target := editTarget(body); target != "" {
			if hero := firstSection(spec, "/", "hero"); hero != nil {
				hero.Subtitle = target
				changed = true
			}
		}
	case headlineWords.MatchString(body) && !strings.Contains(text, "name"):
		if target := editTarget(body); target != "" {
			if hero := firstSection(spec, "/", "hero"); hero != nil {
				hero.Title = target
				changed = true
			}
		}
	case renameWords.MatchString(body):
		if target := editTarget(body); target != "" {
			olds := []string{name}
			if source := quotedSource.FindStringSubmatch(body); source != nil {
				olds = append(olds, source[1])
			}
			spec = renameSpec(spec, olds, target)
			changed = true
		}
	}

	for _, section := range mentionedSections(text, removeVerbs) {
		if hasSection(spec, section) {
			spec = dropSection(spec, section)
			changed = true
		}
	}
	for _, section := range mentionedSections(text, addVerbs) {
		if !hasSection(spec, section) {
			spec = addSection(spec, section, spec.Project.Name)
			changed = true
		}
	}
	for _, line := range []string{"include:", "sections:"} {
		if index := strings.Index(text, line); index >= 0 {
			rest := text[index+len(line):]
			if end := strings.IndexByte(rest, '\n'); end >= 0 {
				rest = rest[:end]
			}
			for alias, section := range sectionAliases {
				if containsAny(rest, alias) && !hasSection(spec, section) {
					spec = addSection(spec, section, spec.Project.Name)
					changed = true
				}
			}
		}
	}

	if hero := firstSection(spec, "/", "hero"); hero != nil && strings.Contains(text, "hero") {
		switch {
		case heroSplit.MatchString(text):
			hero.Layout, changed = "split", true
		case heroCentered.MatchString(text):
			hero.Layout, changed = "centered", true
		case heroStatement.MatchString(text):
			hero.Layout, changed = "statement", true
		}
	}
	if features := firstSection(spec, "/", "features"); features != nil {
		switch {
		case featuresBento.MatchString(text):
			features.Layout, changed = "bento", true
		case featuresList.MatchString(text):
			features.Layout, changed = "list", true
		case featuresCards.MatchString(text):
			features.Layout, changed = "cards", true
		}
	}

	// Style lines from the composer apply first; words typed in the
	// instruction itself win when the two disagree.
	directives := strings.ToLower(strings.Join(directiveLine.FindAllString(instruction, -1), "\n"))
	typed := strings.ToLower(body)
	design := applyStyleWords(spec.Design, directives)
	design = applyStyleWords(design, typed)
	if darkWords.MatchString(typed) && !darkBarOnly.MatchString(typed) {
		design.Scheme = "dark"
	} else if lightWords.MatchString(typed) {
		design.Scheme = "light"
	}
	if design != spec.Design {
		spec.Design = design
		changed = true
	}

	if !changed {
		return Spec{}, &EditError{Message: mockEditHelp}
	}
	return spec, nil
}

const mockEditHelp = `The built-in generator couldn't apply that change. It understands edits like: rename it to "Fieldnote", change the headline to "…", change the button to "…", add testimonials / FAQ / stats / pricing, remove the FAQ, make it dark, use a green accent, serif headings, a split or centered hero, bento features. Set OPENAI_API_KEY and GENERATION_PROVIDER=openai for free-form edits.`

// editTarget is the new value in "… to "X"" or a bare "… to X" at the end.
func editTarget(text string) string {
	if match := quotedTarget.FindAllStringSubmatch(text, -1); len(match) > 0 {
		return strings.TrimSpace(match[len(match)-1][1])
	}
	if match := bareTarget.FindStringSubmatch(strings.TrimSpace(text)); match != nil {
		return strings.TrimSpace(match[1])
	}
	return ""
}

// mentionedSections returns the sections named right after one of the verbs.
func mentionedSections(text, verbs string) []string {
	pattern := regexp.MustCompile(`\b` + verbs + `\s+(?:the\s+|a\s+|an\s+|some\s+|more\s+)?([a-z -]{2,30})`)
	seen := map[string]bool{}
	out := []string{}
	for _, match := range pattern.FindAllStringSubmatch(text, -1) {
		phrase := match[1]
		for _, clause := range listSplit.Split(phrase, -1) {
			for alias, section := range sectionAliases {
				if strings.HasPrefix(strings.TrimSpace(clause), alias) && !seen[section] {
					seen[section] = true
					out = append(out, section)
				}
			}
		}
	}
	return out
}

func addSection(spec Spec, section, name string) Spec {
	switch section {
	case "testimonials":
		return ensureSection(spec, "/", "features", testimonialSection(name))
	case "faq":
		return ensureFAQ(spec, name)
	case "stats":
		return ensureSection(spec, "/", "hero", statsSection())
	case "pricing":
		return ensureSection(spec, "/", "testimonials", Section{
			Type:     "pricing",
			Title:    "Simple pricing",
			Subtitle: "Start free. Upgrade when it earns its keep.",
			Items: []Item{
				{Title: "Starter", Price: "$0", Description: "The essentials | One workspace | Community support"},
				{Title: "Pro", Price: "$19", Description: "Everything in Starter | Unlimited workspaces | Priority support", Featured: true},
				{Title: "Team", Price: "$49", Description: "Everything in Pro | Shared billing | Admin controls"},
			},
		})
	case "signup":
		return ensureSection(spec, "/", "cta", Section{
			Type:         "signup",
			Title:        "Create your " + name + " account",
			Subtitle:     "It takes less than a minute.",
			PrimaryLabel: "Create account",
		})
	case "cta":
		return ensureSection(spec, "/", "testimonials", Section{
			Type:         "cta",
			Title:        "Ready to try " + name + "?",
			Subtitle:     "Start free today. No card needed.",
			PrimaryLabel: "Get started",
		})
	case "footer":
		return ensureSection(spec, "/", "cta", footer(name))
	}
	return spec
}

// renameSpec replaces every old name with the new one across all copy.
func renameSpec(spec Spec, olds []string, next string) Spec {
	replace := func(value string) string {
		for _, old := range olds {
			old = strings.TrimSpace(old)
			if old == "" || strings.EqualFold(old, next) {
				continue
			}
			pattern := regexp.MustCompile(`(?i)` + regexp.QuoteMeta(old))
			value = pattern.ReplaceAllLiteralString(value, next)
		}
		return value
	}
	spec.Project.Name = next
	for i := range spec.Pages {
		for j := range spec.Pages[i].Sections {
			section := &spec.Pages[i].Sections[j]
			if section.Type == "navbar" {
				section.Title = next
			}
			section.Title = replace(section.Title)
			section.Subtitle = replace(section.Subtitle)
			section.PrimaryLabel = replace(section.PrimaryLabel)
			section.SecondaryLabel = replace(section.SecondaryLabel)
			for k := range section.Items {
				section.Items[k].Title = replace(section.Items[k].Title)
				section.Items[k].Description = replace(section.Items[k].Description)
			}
		}
	}
	return spec
}

func cloneSpec(spec Spec) Spec {
	out := spec
	out.Pages = make([]Page, len(spec.Pages))
	for i, page := range spec.Pages {
		page.Sections = append([]Section(nil), page.Sections...)
		for j := range page.Sections {
			page.Sections[j].Items = append([]Item(nil), page.Sections[j].Items...)
		}
		out.Pages[i] = page
	}
	return out
}
