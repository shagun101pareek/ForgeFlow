package generation

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxPages           = 4
	maxSectionsPerPage = 8
	maxItemsPerSection = 6
	maxTitleLen        = 120
	maxSubtitleLen     = 400
	maxItemLen         = 240
)

var (
	routePattern = regexp.MustCompile(`^/[a-z0-9/-]*$`)
	allowedTypes = map[string]struct{}{
		"navbar":       {},
		"hero":         {},
		"features":     {},
		"pricing":      {},
		"testimonials": {},
		"signup":       {},
		"cta":          {},
		"faq":          {},
		"stats":        {},
		"footer":       {},
	}
)

// designAccents are the accent colors the generated stylesheet defines.
var designAccents = []string{"ink", "indigo", "violet", "forest", "clay", "rose"}

type Spec struct {
	Project Project `json:"project"`
	Design  Design  `json:"design"`
	Pages   []Page  `json:"pages"`
}

type Design struct {
	Mood    string `json:"mood"`
	Density string `json:"density"`
	Accent  string `json:"accent"`
	Type    string `json:"type"`
	Scheme  string `json:"scheme"`
}

type Project struct {
	Name string `json:"name"`
}

type Page struct {
	Name     string    `json:"name"`
	Route    string    `json:"route"`
	Sections []Section `json:"sections"`
}

type Section struct {
	Type           string `json:"type"`
	Layout         string `json:"layout"`
	Title          string `json:"title"`
	Subtitle       string `json:"subtitle"`
	PrimaryLabel   string `json:"primaryLabel"`
	PrimaryRoute   string `json:"primaryRoute"`
	SecondaryLabel string `json:"secondaryLabel"`
	SecondaryRoute string `json:"secondaryRoute"`
	Image          string `json:"image,omitempty"`
	Items          []Item `json:"items"`
}

type Item struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Price       string `json:"price"`
	Route       string `json:"route"`
	Featured    bool   `json:"featured"`
}

func Normalize(spec Spec, fallbackName string) (Spec, error) {
	spec.Project.Name = clip(spec.Project.Name, maxTitleLen)
	if spec.Project.Name == "" {
		spec.Project.Name = clip(fallbackName, maxTitleLen)
	}
	if spec.Project.Name == "" {
		spec.Project.Name = "ForgeFlow"
	}
	spec.Design = normalizeDesign(spec.Design)

	if len(spec.Pages) > maxPages {
		spec.Pages = spec.Pages[:maxPages]
	}

	pages := make([]Page, 0, len(spec.Pages))
	seenRoutes := map[string]struct{}{}
	for i, page := range spec.Pages {
		page.Name = clip(page.Name, maxTitleLen)
		if page.Name == "" {
			page.Name = "Page"
		}
		page.Route = normalizeRoute(page.Route, page.Name, i)
		if _, exists := seenRoutes[page.Route]; exists {
			continue
		}
		seenRoutes[page.Route] = struct{}{}

		if len(page.Sections) > maxSectionsPerPage {
			page.Sections = page.Sections[:maxSectionsPerPage]
		}
		sections := make([]Section, 0, len(page.Sections))
		for _, section := range page.Sections {
			section.Type = strings.ToLower(strings.TrimSpace(section.Type))
			if _, ok := allowedTypes[section.Type]; !ok {
				continue
			}
			section.Title = clip(section.Title, maxTitleLen)
			section.Subtitle = clip(section.Subtitle, maxSubtitleLen)
			section.PrimaryLabel = clip(section.PrimaryLabel, 40)
			section.SecondaryLabel = clip(section.SecondaryLabel, 40)
			section.PrimaryRoute = cleanRoute(section.PrimaryRoute)
			section.SecondaryRoute = cleanRoute(section.SecondaryRoute)
			section.Layout = normalizeLayout(section.Type, section.Layout)
			if len(section.Items) > maxItemsPerSection {
				section.Items = section.Items[:maxItemsPerSection]
			}
			items := make([]Item, 0, len(section.Items))
			for _, item := range section.Items {
				item.Title = clip(item.Title, maxItemLen)
				item.Description = clip(item.Description, maxItemLen)
				item.Price = clip(item.Price, 40)
				item.Route = cleanRoute(item.Route)
				if item.Title == "" && item.Description == "" && item.Price == "" {
					continue
				}
				items = append(items, item)
			}
			section.Items = normalizeFeatured(section.Type, items)
			sections = append(sections, section)
		}
		if len(sections) == 0 {
			sections = append(sections, Section{
				Type:   "hero",
				Layout: "statement",
				Title:  page.Name,
			})
		}
		page.Sections = sections
		pages = append(pages, page)
	}

	if len(pages) == 0 {
		pages = append(pages, Page{
			Name:  "Home",
			Route: "/",
			Sections: []Section{{
				Type:     "hero",
				Layout:   "statement",
				Title:    spec.Project.Name,
				Subtitle: "Describe the product to shape this page.",
			}},
		})
	}
	if pages[0].Route != "/" {
		pages[0].Route = "/"
	}

	spec.Pages = pages
	return spec, nil
}

func normalizeDesign(design Design) Design {
	design.Mood = oneOf(design.Mood, "editorial", "operational", "product", "commercial")
	design.Density = oneOf(design.Density, "airy", "compact")
	design.Accent = oneOf(design.Accent, designAccents...)
	design.Type = oneOf(design.Type, "serif", "sans")
	design.Scheme = oneOf(design.Scheme, "light", "dark")
	return design
}

func normalizeLayout(sectionType, layout string) string {
	switch sectionType {
	case "hero":
		if choice := oneOf(layout, "statement", "split", "centered"); choice != "" {
			return choice
		}
		return "statement"
	case "features":
		if choice := oneOf(layout, "cards", "list", "bento"); choice != "" {
			return choice
		}
		return "cards"
	default:
		return ""
	}
}

func normalizeFeatured(sectionType string, items []Item) []Item {
	if sectionType != "pricing" {
		for i := range items {
			items[i].Featured = false
		}
		return items
	}
	seen := false
	for i := range items {
		if items[i].Featured && !seen {
			seen = true
			continue
		}
		items[i].Featured = false
	}
	return items
}

func oneOf(value string, allowed ...string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	for _, item := range allowed {
		if value == item {
			return value
		}
	}
	return ""
}

func normalizeRoute(route, name string, index int) string {
	route = cleanRoute(route)
	if route == "/" || routePattern.MatchString(route) && route != "" {
		if index == 0 {
			return "/"
		}
		if route == "/" {
			return "/" + slug(name)
		}
		return route
	}
	if index == 0 {
		return "/"
	}
	return "/" + slug(name)
}

func cleanRoute(route string) string {
	route = strings.ToLower(strings.TrimSpace(route))
	if route == "" {
		return ""
	}
	if !strings.HasPrefix(route, "/") {
		route = "/" + route
	}
	route = strings.ReplaceAll(route, " ", "")
	if route != "/" && !routePattern.MatchString(route) {
		return ""
	}
	return route
}

func slug(name string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(name) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash && b.Len() > 0 {
			b.WriteByte('-')
			lastDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "page"
	}
	return out
}

func clip(value string, max int) string {
	value = strings.TrimSpace(value)
	if utf8.RuneCountInString(value) <= max {
		return value
	}
	runes := []rune(value)
	return string(runes[:max])
}
