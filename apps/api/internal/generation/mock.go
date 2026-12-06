package generation

import (
	"context"
	"regexp"
	"strings"
	"unicode/utf8"
)

type Mock struct{}

func (Mock) GenerateSpec(_ context.Context, projectName, prompt string) (Spec, error) {
	name := strings.TrimSpace(projectName)
	if brand := promptBrand(prompt); brand != "" {
		name = brand
	}
	if name == "" {
		name = "ForgeFlow"
	}
	var spec Spec
	switch classifyPrompt(prompt) {
	case "dashboard":
		spec = dashboardSpec(name)
	case "portfolio":
		spec = portfolioSpec(name)
	case "pricing":
		spec = pricingSpec(name)
	default:
		spec = landingSpec(name)
	}
	return shapeSpec(spec, name, prompt), nil
}

func classifyPrompt(prompt string) string {
	text := strings.ToLower(prompt)
	switch {
	case strings.Contains(text, "dashboard"):
		return "dashboard"
	case strings.Contains(text, "portfolio"):
		return "portfolio"
	case strings.Contains(text, "pricing page") || (strings.Contains(text, "pricing") && !strings.Contains(text, "landing")):
		return "pricing"
	default:
		return "landing"
	}
}

func landingSpec(name string) Spec {
	return Spec{
		Project: Project{Name: name},
		Design:  Design{Mood: "product", Density: "airy", Accent: "indigo", Type: "sans"},
		Pages: []Page{
			{
				Name:  "Home",
				Route: "/",
				Sections: []Section{
					navbar(name, []Item{{Title: "Pricing", Route: "/pricing"}, {Title: "Sign up", Route: "/signup"}}),
					{
						Type:           "hero",
						Layout:         "split",
						Title:          name + " keeps the work moving",
						Subtitle:       "Everything you need to get going, in one calm place. Start free and upgrade when it earns its keep.",
						PrimaryLabel:   "Start free",
						PrimaryRoute:   "/signup",
						SecondaryLabel: "View pricing",
						SecondaryRoute: "/pricing",
					},
					{
						Type:     "features",
						Layout:   "cards",
						Title:    "Built for the first version",
						Subtitle: "Three things " + name + " does differently.",
						Items: []Item{
							{Title: "Set up in minutes", Description: "Sign up, follow two short steps, and " + name + " is ready before your coffee cools."},
							{Title: "Everything in one place", Description: "No more tabs and spreadsheets: the work, the people, and the next step live together."},
							{Title: "Grows with you", Description: "Start on your own, invite the team later, and keep every setting you already chose."},
						},
					},
					{
						Type:  "testimonials",
						Title: "Loved by people who use " + name,
						Items: []Item{
							{Title: "Ava Chen, Operations lead", Description: "We set " + name + " up on a Monday. By Wednesday nobody remembered the old way."},
							{Title: "Noah Patel, Founder", Description: "It's the first tool the whole team opened without being asked twice."},
						},
					},
					{
						Type:         "cta",
						Title:        "Ready to try " + name + "?",
						Subtitle:     "Create an account and open the workspace.",
						PrimaryLabel: "Create account",
						PrimaryRoute: "/signup",
					},
					footer(name),
				},
			},
			{
				Name:  "Pricing",
				Route: "/pricing",
				Sections: []Section{
					{
						Type:     "pricing",
						Title:    "Simple pricing",
						Subtitle: "Start small. Upgrade when the team grows.",
						Items: []Item{
							{Title: "Starter", Price: "$0", Description: "1 project | Live preview | Community support", Route: "/signup"},
							{Title: "Pro", Price: "$19", Description: "Unlimited projects | Custom pages | Email support", Route: "/signup"},
							{Title: "Team", Price: "$49", Description: "Shared workspace | Priority support | Export", Route: "/signup"},
						},
					},
					{
						Type:  "faq",
						Title: "Questions",
						Items: []Item{
							{Title: "Can I change plans later?", Description: "Yes. Pick a plan now and switch whenever your needs change."},
							{Title: "Is there a free start?", Description: "The Starter plan is free and includes a live preview."},
						},
					},
				},
			},
			{
				Name:  "Sign up",
				Route: "/signup",
				Sections: []Section{
					{
						Type:         "signup",
						Title:        "Create your " + name + " account",
						Subtitle:     "Use your email to open the workspace.",
						PrimaryLabel: "Create account",
					},
				},
			},
		},
	}
}

func dashboardSpec(name string) Spec {
	return Spec{
		Project: Project{Name: name},
		Design:  Design{Mood: "operational", Density: "compact", Accent: "ink", Type: "sans"},
		Pages: []Page{
			{
				Name:  "Overview",
				Route: "/",
				Sections: []Section{
					navbar(name, []Item{{Title: "Projects", Route: "/projects"}}),
					{
						Type:         "hero",
						Layout:       "statement",
						Title:        name + " overview",
						Subtitle:     "See active work, recent updates, and the next thing to review.",
						PrimaryLabel: "New project",
						PrimaryRoute: "/projects",
					},
					{
						Type:  "stats",
						Title: "Today",
						Items: []Item{
							{Title: "12", Description: "Active projects"},
							{Title: "4", Description: "Waiting for review"},
							{Title: "28", Description: "Previews this week"},
						},
					},
					{
						Type:   "features",
						Layout: "list",
						Title:  "Recent work",
						Items: []Item{
							{Title: "Launch page", Description: "Hero, pricing, and signup are ready for review."},
							{Title: "Customer portal", Description: "Dashboard cards cover projects and account status."},
							{Title: "Onboarding", Description: "A short form collects the account details."},
						},
					},
				},
			},
			{
				Name:  "Projects",
				Route: "/projects",
				Sections: []Section{
					{
						Type:     "features",
						Layout:   "list",
						Title:    "Projects",
						Subtitle: "Open a card to keep working.",
						Items: []Item{
							{Title: "Northstar", Description: "Marketing site with pricing and a signup form."},
							{Title: "Atlas", Description: "Internal dashboard for the operations team."},
							{Title: "Harbor", Description: "Portfolio page with selected case studies."},
						},
					},
					{
						Type:         "cta",
						Title:        "Start another project",
						Subtitle:     "Keep the next one in the same workspace.",
						PrimaryLabel: "Back to overview",
						PrimaryRoute: "/",
					},
				},
			},
		},
	}
}

func portfolioSpec(name string) Spec {
	return Spec{
		Project: Project{Name: name},
		Design:  Design{Mood: "editorial", Density: "airy", Accent: "clay", Type: "serif"},
		Pages: []Page{
			{
				Name:  "Work",
				Route: "/",
				Sections: []Section{
					navbar(name, []Item{{Title: "Contact", Route: "/contact"}}),
					{
						Type:           "hero",
						Layout:         "statement",
						Title:          name,
						Subtitle:       "Selected product work, from first sketch to a clickable interface.",
						PrimaryLabel:   "View work",
						SecondaryLabel: "Contact",
						SecondaryRoute: "/contact",
					},
					{
						Type:   "features",
						Layout: "list",
						Title:  "Selected projects",
						Items: []Item{
							{Title: "Fieldnotes", Description: "A writing product with a quiet reading layout and a simple account form."},
							{Title: "Lumen", Description: "A SaaS marketing page with pricing, testimonials, and a clear call to action."},
							{Title: "Kin", Description: "A team dashboard that leads with status and recent work."},
						},
					},
					{
						Type:  "testimonials",
						Title: "Notes from collaborators",
						Items: []Item{
							{Title: "Maya Ortiz", Description: "The portfolio felt like the product: direct, clickable, and easy to follow."},
							{Title: "Jonah Ellis", Description: "We could move from the work to a conversation without leaving the page."},
						},
					},
					footer(name),
				},
			},
			{
				Name:  "Contact",
				Route: "/contact",
				Sections: []Section{
					{
						Type:         "signup",
						Title:        "Start a project with " + name,
						Subtitle:     "Send your name and email. The form confirms the message in the preview.",
						PrimaryLabel: "Send message",
					},
					{
						Type:         "cta",
						Title:        "Prefer to look around first?",
						PrimaryLabel: "Back to work",
						PrimaryRoute: "/",
					},
				},
			},
		},
	}
}

func pricingSpec(name string) Spec {
	return Spec{
		Project: Project{Name: name},
		Design:  Design{Mood: "commercial", Density: "airy", Accent: "forest", Type: "sans"},
		Pages: []Page{
			{
				Name:  "Pricing",
				Route: "/",
				Sections: []Section{
					navbar(name, []Item{{Title: "Sign up", Route: "/signup"}}),
					{
						Type:         "hero",
						Layout:       "centered",
						Title:        "Pricing for " + name,
						Subtitle:     "Pick a plan, compare what is included, and continue to signup.",
						PrimaryLabel: "Choose a plan",
						PrimaryRoute: "/signup",
					},
					{
						Type:  "pricing",
						Title: "Plans",
						Items: []Item{
							{Title: "Starter", Price: "$0", Description: "1 project | Preview | Email signup", Route: "/signup"},
							{Title: "Studio", Price: "$24", Description: "10 projects | Custom pages | Testimonials", Route: "/signup", Featured: true},
							{Title: "Company", Price: "$79", Description: "Unlimited projects | Shared review | Support", Route: "/signup"},
						},
					},
					{
						Type:  "faq",
						Title: "Before you choose",
						Items: []Item{
							{Title: "What happens after signup?", Description: "You land in the workspace with the plan you selected."},
							{Title: "Can I stay on Starter?", Description: "Yes. Starter is enough to try the preview and the signup flow."},
						},
					},
					{
						Type:         "cta",
						Title:        "Start with a plan",
						PrimaryLabel: "Create account",
						PrimaryRoute: "/signup",
					},
					footer(name),
				},
			},
			{
				Name:  "Sign up",
				Route: "/signup",
				Sections: []Section{
					{
						Type:         "signup",
						Title:        "Create your account",
						Subtitle:     "The form stays in the preview so you can try the flow.",
						PrimaryLabel: "Create account",
					},
				},
			},
		},
	}
}

func shapeSpec(spec Spec, name, prompt string) Spec {
	kind := classifyPrompt(prompt)
	text := strings.ToLower(prompt)
	// Layout defaults keep each card visually distinct; prompt words still add extras.
	wantTestimonials := kind == "landing" || kind == "portfolio" ||
		strings.Contains(text, "testimonial") || strings.Contains(text, "quotes")
	wantFAQ := kind == "pricing" ||
		strings.Contains(text, "faq") || strings.Contains(text, "question")
	wantStats := kind == "dashboard" ||
		strings.Contains(text, "stats") || strings.Contains(text, "statistics") || strings.Contains(text, "metrics")

	if wantTestimonials {
		spec = ensureSection(spec, "/", "features", testimonialSection(name))
	} else {
		spec = dropSection(spec, "testimonials")
	}
	if wantFAQ {
		spec = ensureFAQ(spec, name)
	} else {
		spec = dropSection(spec, "faq")
	}
	if wantStats {
		spec = ensureSection(spec, "/", "hero", statsSection())
	} else if kind != "dashboard" {
		spec = dropSection(spec, "stats")
	}
	spec = applyLayoutAccent(spec, kind)
	spec = applyPromptCopy(spec, kind, name, prompt)
	spec.Design = applyStyleWords(spec.Design, text)
	return spec
}

// accentWords maps color words in a prompt to the accent that carries them.
var accentWords = []struct {
	accent string
	words  []string
}{
	{"violet", []string{"violet", "purple", "lavender"}},
	{"rose", []string{"rose", "pink", "red", "coral"}},
	{"forest", []string{"forest", "green", "emerald", "teal"}},
	{"clay", []string{"clay", "orange", "terracotta", "amber", "warm"}},
	{"indigo", []string{"indigo", "blue", "navy"}},
	{"ink", []string{"monochrome", "black and white", "ink", "grayscale"}},
}

// applyStyleWords lets explicit style words in the prompt override the
// layout's default design, so "dark", "green", or "serif" change the result.
func applyStyleWords(design Design, text string) Design {
	if containsAny(text, "dark mode", "dark theme", "dark scheme", "dark ui", "dark background", "night", "all dark", "darkmode") {
		design.Scheme = "dark"
	} else if containsAny(text, "light mode", "light theme", "light scheme", "light background") {
		design.Scheme = "light"
	}
	for _, option := range accentWords {
		if containsAny(text, option.words...) {
			design.Accent = option.accent
			break
		}
	}
	switch {
	case containsAny(text, "sans-serif", "sans serif", "geometric type"):
		design.Type = "sans"
	case containsAny(text, "serif headings", "serif type", "serif font", "editorial type", "serif"):
		design.Type = "serif"
	}
	switch {
	case containsAny(text, "compact", "dense", "tight spacing"):
		design.Density = "compact"
	case containsAny(text, "airy", "spacious", "minimal", "generous spacing", "breathing room", "more space", "more whitespace"):
		design.Density = "airy"
	}
	return design
}

// containsAny reports whether text holds any of the words as whole words, so
// "red" does not match "featured" and "ink" does not match "link".
func containsAny(text string, words ...string) bool {
	for _, word := range words {
		pattern := `\b` + regexp.QuoteMeta(strings.TrimSpace(word)) + `\b`
		if regexp.MustCompile(pattern).MatchString(text) {
			return true
		}
	}
	return false
}

func applyLayoutAccent(spec Spec, kind string) Spec {
	title := ""
	switch kind {
	case "dashboard":
		title = "What needs attention"
	case "portfolio":
		title = "Selected projects"
	case "pricing":
		title = "Compare plans"
	case "landing":
		title = "Why teams switch"
	}
	if title == "" {
		return spec
	}
	for i, page := range spec.Pages {
		if page.Route != "/" {
			continue
		}
		for j, section := range page.Sections {
			if section.Type != "features" {
				continue
			}
			spec.Pages[i].Sections[j].Title = title
			return spec
		}
	}
	return spec
}

const (
	maxHeroSentence = 140
	maxFeatureCards = 3
	// A list only becomes feature titles when every entry is short;
	// otherwise it is a sentence with a clause, not a list.
	maxFeatureTitleWords = 4
)

var (
	directiveLine      = regexp.MustCompile(`(?im)^\s*(style|include|sections|tone)\s*:.*$`)
	instructionPattern = regexp.MustCompile(`(?i)^(?:please\s+)?(?:build|create|make|design|generate|draft)\s+(?:me\s+)?(?:(?:an?|the)\s+)?(?:[\w-]+\s+){0,4}?(?:for|of)\s+(.+)$`)
	brandPattern       = regexp.MustCompile(`^([A-Z][\w'&.-]*(?:\s+[A-Z][\w'&.-]*){0,2})`)
)

// promptBody drops the "Style:" and "Include:" lines the editor's composer
// appends, so they shape the design without leaking into the copy.
func promptBody(prompt string) string {
	return strings.TrimSpace(directiveLine.ReplaceAllString(prompt, ""))
}

// promptSubject strips an instruction like "Build a landing page for" and
// returns what follows, or "" when the prompt is already a description.
func promptSubject(prompt string) string {
	sentence := promptSentence(promptBody(prompt))
	match := instructionPattern.FindStringSubmatch(sentence)
	if match == nil {
		return ""
	}
	return strings.TrimSpace(match[1])
}

// promptBrand returns a product or person name that opens the subject, as in
// "Build a dashboard for Harbor" or "a portfolio for Mara Lin, a designer".
func promptBrand(prompt string) string {
	subject := promptSubject(prompt)
	match := brandPattern.FindString(subject)
	if match == "" {
		return ""
	}
	first := strings.Fields(match)[0]
	switch strings.ToLower(first) {
	case "a", "an", "the", "my", "our", "your", "this", "that", "it":
		return ""
	}
	if len(first) <= 3 && strings.ToUpper(first) == first {
		return ""
	}
	return strings.TrimRight(match, ".,;:")
}

func promptSentence(prompt string) string {
	text := strings.Join(strings.Fields(prompt), " ")
	if text == "" {
		return ""
	}
	end := len(text)
	for i, r := range text {
		if r == '.' || r == '!' || r == '?' {
			end = i + utf8.RuneLen(r)
			break
		}
	}
	sentence := text[:end]
	if utf8.RuneCountInString(sentence) <= maxHeroSentence {
		return sentence
	}
	runes := []rune(sentence)
	cut := maxHeroSentence
	for cut > 0 && runes[cut-1] != ' ' {
		cut--
	}
	if cut == 0 {
		cut = maxHeroSentence
	}
	return strings.TrimSpace(string(runes[:cut]))
}

func dropSection(spec Spec, sectionType string) Spec {
	for i, page := range spec.Pages {
		kept := make([]Section, 0, len(page.Sections))
		for _, section := range page.Sections {
			if section.Type != sectionType {
				kept = append(kept, section)
			}
		}
		spec.Pages[i].Sections = kept
	}
	return spec
}

func ensureSection(spec Spec, route, after string, section Section) Spec {
	if hasSection(spec, section.Type) {
		return spec
	}
	for i, page := range spec.Pages {
		if page.Route != route {
			continue
		}
		spec.Pages[i] = insertAfter(page, after, section)
		return spec
	}
	if len(spec.Pages) == 0 {
		return spec
	}
	spec.Pages[0] = insertAfter(spec.Pages[0], after, section)
	return spec
}

func ensureFAQ(spec Spec, name string) Spec {
	if hasSection(spec, "faq") {
		return spec
	}
	section := faqSection(name)
	for i, page := range spec.Pages {
		for _, existing := range page.Sections {
			if existing.Type == "pricing" {
				spec.Pages[i] = insertAfter(page, "pricing", section)
				return spec
			}
		}
	}
	return ensureSection(spec, "/", "features", section)
}

func insertAfter(page Page, after string, section Section) Page {
	out := make([]Section, 0, len(page.Sections)+1)
	inserted := false
	for _, existing := range page.Sections {
		out = append(out, existing)
		if !inserted && existing.Type == after {
			out = append(out, section)
			inserted = true
		}
	}
	if inserted {
		page.Sections = out
		return page
	}
	out = out[:0]
	for _, existing := range page.Sections {
		if existing.Type == "footer" {
			out = append(out, section)
		}
		out = append(out, existing)
	}
	if len(out) == len(page.Sections) {
		out = append(out, section)
	}
	page.Sections = out
	return page
}

func hasSection(spec Spec, sectionType string) bool {
	for _, page := range spec.Pages {
		for _, section := range page.Sections {
			if section.Type == sectionType {
				return true
			}
		}
	}
	return false
}

func testimonialSection(name string) Section {
	return Section{
		Type:  "testimonials",
		Title: "Notes on " + name,
		Items: []Item{
			{Title: "Ava Chen, Operations lead", Description: "We set " + name + " up on a Monday. By Wednesday nobody remembered the old way."},
			{Title: "Noah Patel, Founder", Description: "It's the first tool the whole team opened without being asked twice."},
		},
	}
}

func faqSection(name string) Section {
	return Section{
		Type:  "faq",
		Title: "Questions",
		Items: []Item{
			{Title: "Where do I start?", Description: "Create an account and open the " + name + " workspace."},
			{Title: "Can I change plans later?", Description: "Yes. Switch or cancel any time from your account settings."},
		},
	}
}

func statsSection() Section {
	return Section{
		Type:  "stats",
		Title: "At a glance",
		Items: []Item{
			{Title: "12", Description: "Active projects"},
			{Title: "4", Description: "Waiting for review"},
			{Title: "28", Description: "Previews this week"},
		},
	}
}

func navbar(brand string, links []Item) Section {
	return Section{Type: "navbar", Title: brand, Items: links}
}

func footer(name string) Section {
	return Section{Type: "footer", Title: name, Subtitle: "Made with care, from first idea to launch."}
}
