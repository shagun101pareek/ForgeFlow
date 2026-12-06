package generation

import (
	"context"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestMockProviderReturnsExistingSpec(t *testing.T) {
	spec, err := Mock{}.GenerateSpec(context.Background(), "Northstar", "Build a SaaS landing page")
	if err != nil {
		t.Fatalf("generate spec: %v", err)
	}
	if spec.Project.Name != "Northstar" {
		t.Fatalf("project = %s", spec.Project.Name)
	}
	if spec.Pages[0].Route != "/" {
		t.Fatalf("first route = %s", spec.Pages[0].Route)
	}

	types := sectionTypes(spec)
	for _, want := range []string{"navbar", "hero", "features", "testimonials", "cta", "pricing", "signup", "footer"} {
		if !strings.Contains(types, want) {
			t.Fatalf("spec missing %s in %s", want, types)
		}
	}
	for _, absent := range []string{"faq", "stats"} {
		if strings.Contains(types, absent) {
			t.Fatalf("default landing included %s", absent)
		}
	}

	normalized, err := Normalize(spec, "Northstar")
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	files := GenerateFiles(normalized)
	if len(files) != 2 || files[0].Path != "/App.js" {
		t.Fatalf("files = %#v", files)
	}
	if !strings.Contains(files[0].Code, "setRoute") || !strings.Contains(files[0].Code, `type="email"`) {
		t.Fatal("mock spec did not reach the code generator")
	}
}

func TestPromptAddsRequestedSections(t *testing.T) {
	plain, err := Mock{}.GenerateSpec(context.Background(), "Northstar", "A SaaS landing page for a product team")
	if err != nil {
		t.Fatal(err)
	}
	plainTypes := sectionTypes(plain)
	if !strings.Contains(plainTypes, "testimonials") {
		t.Fatalf("landing default missing testimonials in %s", plainTypes)
	}
	for _, absent := range []string{"faq", "stats"} {
		if strings.Contains(plainTypes, absent) {
			t.Fatalf("plain landing included %s", absent)
		}
	}

	asked, err := Mock{}.GenerateSpec(context.Background(), "Northstar", "A SaaS landing page with testimonials, an FAQ, and stats")
	if err != nil {
		t.Fatal(err)
	}
	askedTypes := sectionTypes(asked)
	for _, want := range []string{"testimonials", "faq", "stats"} {
		if !strings.Contains(askedTypes, want) {
			t.Fatalf("requested landing missing %s in %s", want, askedTypes)
		}
	}
	if themeClass(asked) != "theme-landing" {
		t.Fatalf("theme = %s", themeClass(asked))
	}

	dashboard, err := Mock{}.GenerateSpec(context.Background(), "Northstar", "A team dashboard for active projects")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sectionTypes(dashboard), "stats") || themeClass(dashboard) != "theme-dashboard" {
		t.Fatalf("dashboard = %s %s", themeClass(dashboard), sectionTypes(dashboard))
	}

	pricing, err := Mock{}.GenerateSpec(context.Background(), "Northstar", "A pricing page with three plans")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sectionTypes(pricing), "faq") || themeClass(pricing) != "theme-pricing" {
		t.Fatalf("pricing = %s %s", themeClass(pricing), sectionTypes(pricing))
	}
}

func TestMockProviderPatternsAreDeterministic(t *testing.T) {
	prompts := []struct {
		prompt string
		want   string
	}{
		{prompt: "landing page", want: "Why teams switch"},
		{prompt: "SaaS landing page with pricing", want: "Why teams switch"},
		{prompt: "team dashboard", want: "What needs attention"},
		{prompt: "design portfolio", want: "Selected projects"},
		{prompt: "pricing page", want: "Start with a plan"},
		{prompt: "something else", want: "Why teams switch"},
	}

	for _, tc := range prompts {
		first, err := Mock{}.GenerateSpec(context.Background(), "ForgeFlow", tc.prompt)
		if err != nil {
			t.Fatalf("%s: %v", tc.prompt, err)
		}
		second, err := Mock{}.GenerateSpec(context.Background(), "ForgeFlow", tc.prompt)
		if err != nil {
			t.Fatalf("%s again: %v", tc.prompt, err)
		}
		if specText(first) != specText(second) {
			t.Fatalf("%s was not deterministic", tc.prompt)
		}
		if !strings.Contains(specText(first), tc.want) {
			t.Fatalf("%s produced %s", tc.prompt, specText(first))
		}
	}
}

func TestHeroUsesThePromptAsDescriptionNotHeadline(t *testing.T) {
	notes, err := Mock{}.GenerateSpec(context.Background(), "Northstar", "A quiet notes app for people who write every morning.")
	if err != nil {
		t.Fatal(err)
	}
	bakery, err := Mock{}.GenerateSpec(context.Background(), "Northstar", "A neighborhood bakery with seasonal bread and a weekend market.")
	if err != nil {
		t.Fatal(err)
	}
	if heroSubtitle(notes) != "A quiet notes app for people who write every morning." {
		t.Fatalf("subtitle = %q", heroSubtitle(notes))
	}
	if heroSubtitle(notes) == heroSubtitle(bakery) {
		t.Fatal("two landing prompts shared a subtitle")
	}
	for _, spec := range []Spec{notes, bakery} {
		title := heroTitle(spec)
		if !strings.Contains(title, "Northstar") || strings.HasPrefix(title, "A ") {
			t.Fatalf("headline should name the product, not repeat the prompt: %q", title)
		}
	}
	if featureSubtitle(notes) == heroSubtitle(notes) {
		t.Fatal("features intro repeats the hero subtitle")
	}
	if sectionTypes(notes) != sectionTypes(bakery) {
		t.Fatalf("sections changed: %s vs %s", sectionTypes(notes), sectionTypes(bakery))
	}

	again, _ := Mock{}.GenerateSpec(context.Background(), "Northstar", "A quiet notes app for people who write every morning.")
	if heroTitle(again) != heroTitle(notes) {
		t.Fatal("same prompt gave a different headline")
	}

	long := strings.Repeat("seasonal ", 30)
	clipped, err := Mock{}.GenerateSpec(context.Background(), "Northstar", long)
	if err != nil {
		t.Fatal(err)
	}
	if n := utf8.RuneCountInString(heroSubtitle(clipped)); n == 0 || n > maxHeroSentence+1 {
		t.Fatalf("subtitle length = %d (%q)", n, heroSubtitle(clipped))
	}

	blank, err := Mock{}.GenerateSpec(context.Background(), "Northstar", "   ")
	if err != nil {
		t.Fatal(err)
	}
	if heroTitle(blank) != "Northstar keeps the work moving" {
		t.Fatalf("blank prompt headline = %q", heroTitle(blank))
	}
}

func TestFeatureCardsUsePromptList(t *testing.T) {
	plain, err := Mock{}.GenerateSpec(context.Background(), "Northstar", "A quiet notes app for people who write every morning.")
	if err != nil {
		t.Fatal(err)
	}
	if titles := featureTitles(plain); titles[0] != "Set up in minutes" {
		t.Fatalf("titles = %#v", titles)
	}

	cases := []struct {
		prompt string
		want   []string
	}{
		{"A notes app with capture, search, and sharing.", []string{"Capture", "Search", "Sharing"}},
		{"Build a landing page for Fieldnote: three capabilities (capture, link, cite) and a signup form.", []string{"Capture", "Link", "Cite"}},
		{"A notes app with capture, search, sharing, and export.", []string{"Capture", "Search", "Sharing"}},
		{"A bakery including sourdough and seasonal pastries.", []string{"Sourdough", "Seasonal pastries"}},
	}
	for _, tc := range cases {
		spec, err := Mock{}.GenerateSpec(context.Background(), "Northstar", tc.prompt)
		if err != nil {
			t.Fatal(err)
		}
		titles := featureTitles(spec)
		for i, want := range tc.want {
			if titles[i] != want {
				t.Fatalf("%q titles = %#v", tc.prompt, titles)
			}
		}
		if descs := featureDescriptions(spec); !strings.Contains(descs[0], tc.want[0]) {
			t.Fatalf("description does not match its title: %#v", descs)
		}
	}

	sentence, _ := Mock{}.GenerateSpec(context.Background(), "Northstar", "A notes app with a calm editor that people open every morning, and a weekly digest.")
	if titles := featureTitles(sentence); titles[0] != "Set up in minutes" {
		t.Fatalf("a long clause became feature titles: %#v", titles)
	}
}

func TestMockEditsTheCurrentDesign(t *testing.T) {
	base, _ := Mock{}.GenerateSpec(context.Background(), "Northstar", "Build a landing page for Fieldnote, a notes app for researchers.")
	base, _ = Normalize(base, "Northstar")

	renamed, err := Mock{}.EditSpec(context.Background(), "Northstar", base, `change the name from "Fieldnote" to "Margin" simply`)
	if err != nil {
		t.Fatal(err)
	}
	if renamed.Project.Name != "Margin" || strings.Contains(specText(renamed), "Fieldnote") {
		t.Fatalf("rename left the old name: %s", specText(renamed))
	}
	if sectionTypes(renamed) != sectionTypes(base) || heroSubtitle(renamed) == "" {
		t.Fatal("rename changed the page structure")
	}
	if strings.Contains(specText(base), "Margin") {
		t.Fatal("edit mutated the base design")
	}

	bare, err := Mock{}.EditSpec(context.Background(), "Northstar", base, "rename it to Margin")
	if err != nil || bare.Project.Name != "Margin" {
		t.Fatalf("bare rename = %q, %v", bare.Project.Name, err)
	}

	headline, err := Mock{}.EditSpec(context.Background(), "Northstar", base, `change the headline to "Notes that remember"`)
	if err != nil || heroTitle(headline) != "Notes that remember" {
		t.Fatalf("headline = %q, %v", heroTitle(headline), err)
	}

	sections, err := Mock{}.EditSpec(context.Background(), "Northstar", base, "add an FAQ and stats, and remove the testimonials")
	if err != nil {
		t.Fatal(err)
	}
	types := sectionTypes(sections)
	if !strings.Contains(types, "faq") || !strings.Contains(types, "stats") || strings.Contains(types, "testimonials") {
		t.Fatalf("sections = %s", types)
	}

	dark, err := Mock{}.EditSpec(context.Background(), "Northstar", base, "make it dark with a green accent\n\nStyle: light mode.")
	if err != nil || dark.Design.Scheme != "dark" || dark.Design.Accent != "forest" {
		t.Fatalf("design = %+v, %v", dark.Design, err)
	}

	if _, err := (Mock{}).EditSpec(context.Background(), "Northstar", base, "make it feel more like autumn"); err == nil {
		t.Fatal("an edit the mock cannot apply should explain itself")
	} else if !strings.Contains(err.Error(), "rename it to") {
		t.Fatalf("unhelpful error: %v", err)
	}
}

func TestProviderSelection(t *testing.T) {
	mockProvider, err := NewProvider("mock", "")
	if err != nil {
		t.Fatalf("mock provider: %v", err)
	}
	if _, ok := mockProvider.(Mock); !ok {
		t.Fatalf("mock provider type = %T", mockProvider)
	}
	if _, err := mockProvider.GenerateSpec(context.Background(), "ForgeFlow", "landing page"); err != nil {
		t.Fatalf("mock generation without an API key: %v", err)
	}

	openAIProvider, err := NewProvider("openai", "")
	if err != nil {
		t.Fatalf("openai provider: %v", err)
	}
	if _, ok := openAIProvider.(*OpenAI); !ok {
		t.Fatalf("openai provider type = %T", openAIProvider)
	}
	_, err = openAIProvider.GenerateSpec(context.Background(), "ForgeFlow", "landing page")
	if err == nil || !strings.Contains(err.Error(), "api key is not configured") {
		t.Fatalf("openai error = %v", err)
	}

	if _, err := NewProvider("local", ""); err == nil {
		t.Fatal("unknown provider was accepted")
	}
}

func featureSubtitle(spec Spec) string {
	return featuresSection(spec).Subtitle
}

func featuresSection(spec Spec) Section {
	for _, page := range spec.Pages {
		if page.Route != "/" {
			continue
		}
		for _, section := range page.Sections {
			if section.Type == "features" {
				return section
			}
		}
	}
	return Section{}
}

func featureTitles(spec Spec) []string {
	items := featuresSection(spec).Items
	titles := make([]string, len(items))
	for i, item := range items {
		titles[i] = item.Title
	}
	return titles
}

func featureDescriptions(spec Spec) []string {
	items := featuresSection(spec).Items
	descriptions := make([]string, len(items))
	for i, item := range items {
		descriptions[i] = item.Description
	}
	return descriptions
}

func heroSection(spec Spec) Section {
	for _, page := range spec.Pages {
		if page.Route != "/" {
			continue
		}
		for _, section := range page.Sections {
			if section.Type == "hero" {
				return section
			}
		}
	}
	return Section{}
}

func heroTitle(spec Spec) string {
	return heroSection(spec).Title
}

func heroSubtitle(spec Spec) string {
	return heroSection(spec).Subtitle
}

func sectionTypes(spec Spec) string {
	var b strings.Builder
	for _, page := range spec.Pages {
		for _, section := range page.Sections {
			b.WriteString(section.Type)
			b.WriteByte(' ')
		}
	}
	return b.String()
}

func specText(spec Spec) string {
	var b strings.Builder
	b.WriteString(spec.Project.Name)
	for _, page := range spec.Pages {
		b.WriteString(page.Name)
		b.WriteString(page.Route)
		for _, section := range page.Sections {
			b.WriteString(section.Type)
			b.WriteString(section.Title)
			b.WriteString(section.Subtitle)
		}
	}
	return b.String()
}
