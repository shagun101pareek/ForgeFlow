package generation

import (
	"context"
	"strings"
	"testing"
)

func TestNormalizeKeepsInteractivePages(t *testing.T) {
	spec, err := Normalize(Spec{
		Project: Project{Name: "AI Notes"},
		Pages: []Page{
			{
				Name:  "Home",
				Route: "/",
				Sections: []Section{
					{Type: "navbar", Title: "AI Notes", Items: []Item{{Title: "Pricing", Route: "/pricing"}}},
					{Type: "hero", Title: `Say "hello" <script>`, PrimaryLabel: "Start", PrimaryRoute: "/signup"},
					{Type: "unknown", Title: "skip me"},
				},
			},
			{
				Name:  "Pricing",
				Route: "pricing",
				Sections: []Section{
					{Type: "pricing", Title: "Plans", Items: []Item{{Title: "Pro", Price: "$12", Description: "Notes | Search"}}},
				},
			},
		},
	}, "Fallback")
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	if spec.Pages[0].Route != "/" {
		t.Fatalf("home route = %s", spec.Pages[0].Route)
	}
	if spec.Pages[1].Route != "/pricing" {
		t.Fatalf("pricing route = %s", spec.Pages[1].Route)
	}
	if len(spec.Pages[0].Sections) != 2 {
		t.Fatalf("sections = %d, want navbar and hero only", len(spec.Pages[0].Sections))
	}
}

func TestThemeClassMatchesTheFourLayouts(t *testing.T) {
	cases := []struct {
		spec Spec
		want string
	}{
		{dashboardSpec("Northwind"), "theme-dashboard"},
		{portfolioSpec("Northwind"), "theme-portfolio"},
		{pricingSpec("Northwind"), "theme-pricing"},
		{landingSpec("Northwind"), "theme-landing"},
	}
	for _, tc := range cases {
		code := GenerateFiles(tc.spec)[0].Code
		if !strings.Contains(code, tc.want) {
			t.Fatalf("missing %s", tc.want)
		}
	}
	plans := pricingItems(t, buildSite(pricingSpec("Northwind")))
	if !plans[1].Featured || plans[0].Featured || plans[2].Featured {
		t.Fatal("middle plan was not featured")
	}
}

func TestDesignMoodOverridesTheSectionHeuristic(t *testing.T) {
	spec := dashboardSpec("Northwind")
	spec.Design.Mood = "editorial"
	spec.Design.Density = "airy"
	spec.Design.Accent = "clay"
	spec.Design.Type = "serif"
	for i, page := range spec.Pages {
		for j, section := range page.Sections {
			if section.Type == "hero" {
				spec.Pages[i].Sections[j].Layout = "split"
			}
			if section.Type == "features" {
				spec.Pages[i].Sections[j].Layout = "bento"
			}
		}
	}
	code := GenerateFiles(spec)[0].Code
	for _, want := range []string{"theme-portfolio", "density-airy", "accent-clay", "type-serif", `"layout": "split"`, `"layout": "bento"`} {
		if !strings.Contains(code, want) {
			t.Fatalf("missing %s", want)
		}
	}

	spec.Design.Mood = "nope"
	normalized, err := Normalize(spec, "Northwind")
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	if normalized.Design.Mood != "" {
		t.Fatalf("mood = %q", normalized.Design.Mood)
	}
	if themeClass(normalized) != "theme-dashboard" {
		t.Fatalf("fallback theme = %s", themeClass(normalized))
	}
	if heroLayout(normalized.Pages[0].Sections[1].Layout) != "split" {
		t.Fatalf("layout = %s", normalized.Pages[0].Sections[1].Layout)
	}
}

func TestFeaturedPlanBeatsTheMiddleDefault(t *testing.T) {
	spec := pricingSpec("Northwind")
	pricing := &spec.Pages[0].Sections[2]
	if pricing.Type != "pricing" {
		t.Fatalf("section = %s", pricing.Type)
	}
	pricing.Items[0].Featured = true
	pricing.Items[1].Featured = false
	plans := pricingItems(t, buildSite(spec))
	if plans[0].Title != "Starter" || !plans[0].Featured || plans[1].Featured {
		t.Fatalf("starter was not the only featured plan: %+v", plans)
	}
}

func pricingItems(t *testing.T, site siteData) []siteItem {
	t.Helper()
	for _, page := range site.Pages {
		for _, section := range page.Sections {
			if section.Type == "pricing" {
				return section.Items
			}
		}
	}
	t.Fatal("missing pricing section")
	return nil
}

func TestSiteDataKeepsOnlyRealRoutesAndSplitsPlanFeatures(t *testing.T) {
	site := buildSite(landingSpec("Northwind"))
	if !site.Pages[2].CTA || site.Pages[1].CTA {
		t.Fatalf("sign up page should be the nav call to action: %+v", site.Pages)
	}
	hero := site.Pages[0].Sections[0]
	if hero.Type != "hero" || hero.Primary == nil || hero.Primary.Route != "/signup" {
		t.Fatalf("hero action = %+v", hero.Primary)
	}
	plans := pricingItems(t, site)
	if len(plans[0].Features) != 3 || plans[0].Description != "" {
		t.Fatalf("plan features = %+v", plans[0])
	}

	spec := landingSpec("Northwind")
	spec.Pages[0].Sections[1].PrimaryRoute = "/missing"
	broken := buildSite(spec).Pages[0].Sections[0]
	if broken.Primary.Route != "" {
		t.Fatalf("unknown route kept: %q", broken.Primary.Route)
	}
}

func TestContactFormsSkipThePassword(t *testing.T) {
	site := buildSite(portfolioSpec("Mara Lin"))
	for _, section := range site.Pages[1].Sections {
		if section.Type == "signup" && section.Variant != "contact" {
			t.Fatalf("contact form variant = %q", section.Variant)
		}
	}
}

func TestAppClassCarriesSchemeAndDefaults(t *testing.T) {
	spec := landingSpec("Northwind")
	spec.Design.Scheme = "dark"
	spec.Design.Accent = "rose"
	class := appClass(spec)
	for _, want := range []string{"theme-landing", "scheme-dark", "accent-rose"} {
		if !strings.Contains(class, want) {
			t.Fatalf("class %q missing %s", class, want)
		}
	}
	spec.Design = Design{}
	if class := appClass(spec); !strings.Contains(class, "scheme-light") || !strings.Contains(class, "accent-") {
		t.Fatalf("defaults missing from %q", class)
	}
}

func TestCodegenEmitsInteractiveApp(t *testing.T) {
	spec, err := Normalize(Spec{
		Project: Project{Name: "AI Notes"},
		Pages: []Page{
			{
				Name:  "Home",
				Route: "/",
				Sections: []Section{
					{Type: "hero", Title: `Say "hello" <script>`, Subtitle: "Capture ideas", PrimaryLabel: "Get started", PrimaryRoute: "/signup"},
					{Type: "features", Title: "Features", Items: []Item{{Title: "Search", Description: "Find any note"}}},
				},
			},
			{
				Name:  "Signup",
				Route: "/signup",
				Sections: []Section{
					{Type: "signup", Title: "Create your account", PrimaryLabel: "Sign up"},
				},
			},
		},
	}, "AI Notes")
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}

	files := GenerateFiles(spec)
	if len(files) != 2 {
		t.Fatalf("files = %d", len(files))
	}
	if files[0].Path != "/App.js" || files[1].Path != "/styles.css" {
		t.Fatalf("paths = %s %s", files[0].Path, files[1].Path)
	}

	code := files[0].Code
	for _, want := range []string{
		`const INITIAL_ROUTE = "/"`,
		`setRoute`,
		`type="email"`,
		`"password"`,
		`Say \"hello\" <script>`,
		`/signup`,
	} {
		if !strings.Contains(code, want) {
			t.Fatalf("generated app missing %q", want)
		}
	}
}

func TestMockReadsStyleWordsFromThePrompt(t *testing.T) {
	spec, err := Mock{}.GenerateSpec(context.Background(), "Fieldnote", "A landing page in dark mode with a green accent, serif headings, and compact spacing. Link highlights.")
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	want := Design{Mood: "product", Density: "compact", Accent: "forest", Type: "serif", Scheme: "dark"}
	if spec.Design != want {
		t.Fatalf("design = %+v, want %+v", spec.Design, want)
	}

	plain, _ := Mock{}.GenerateSpec(context.Background(), "Harbor", "A dashboard with a dark bar and featured projects to link.")
	if plain.Design.Scheme != "" || plain.Design.Accent != "ink" {
		t.Fatalf("substring words changed the design: %+v", plain.Design)
	}
}

func TestMockNamesTheProductAndDropsTheInstruction(t *testing.T) {
	cases := []struct {
		prompt, brand, subtitle string
	}{
		{
			prompt:   "Build a landing page for Fieldnote, a notes app for researchers who lose a highlight.\n\nStyle: dark scheme, violet accent.\nInclude: testimonials, FAQ.",
			brand:    "Fieldnote",
			subtitle: "Fieldnote, a notes app for researchers who lose a highlight.",
		},
		{prompt: "Build a dashboard for Harbor in dark mode", brand: "Harbor"},
		{prompt: "Create a portfolio for Mara Lin, an independent product designer.", brand: "Mara Lin"},
		{prompt: "Build a SaaS landing page for an AI notes app with a hero and pricing.", brand: ""},
	}
	for _, tc := range cases {
		if got := promptBrand(tc.prompt); got != tc.brand {
			t.Fatalf("brand(%q) = %q, want %q", tc.prompt, got, tc.brand)
		}
		spec, err := Mock{}.GenerateSpec(context.Background(), "Project", tc.prompt)
		if err != nil {
			t.Fatal(err)
		}
		text := specText(spec)
		if strings.Contains(text, tc.prompt[:14]) || strings.Contains(text, "Style:") {
			t.Fatalf("instruction leaked into copy: %s", text)
		}
		if tc.brand != "" && spec.Project.Name != tc.brand {
			t.Fatalf("project name = %q, want %q", spec.Project.Name, tc.brand)
		}
		if tc.subtitle != "" && heroSubtitle(spec) != tc.subtitle {
			t.Fatalf("subtitle = %q", heroSubtitle(spec))
		}
	}
}
