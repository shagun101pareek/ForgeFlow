package generation

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

type File struct {
	Path string `json:"path"`
	Code string `json:"code"`
}

// GenerateFiles turns a normalized spec into a two-file React app: App.js holds
// the site content as data plus a small interactive component runtime, and
// styles.css holds the design system that the spec's design fields select.
func GenerateFiles(spec Spec) []File {
	return []File{
		{Path: "/App.js", Code: generateApp(spec)},
		{Path: "/styles.css", Code: appCSS},
	}
}

type siteData struct {
	Brand   string     `json:"brand"`
	Eyebrow string     `json:"eyebrow"`
	Pages   []sitePage `json:"pages"`
}

type sitePage struct {
	Name     string        `json:"name"`
	Route    string        `json:"route"`
	CTA      bool          `json:"cta,omitempty"`
	Sections []siteSection `json:"sections"`
}

type siteSection struct {
	Type      string      `json:"type"`
	Layout    string      `json:"layout,omitempty"`
	Variant   string      `json:"variant,omitempty"`
	Title     string      `json:"title,omitempty"`
	Subtitle  string      `json:"subtitle,omitempty"`
	Primary   *siteAction `json:"primary,omitempty"`
	Secondary *siteAction `json:"secondary,omitempty"`
	Image     string      `json:"image,omitempty"`
	Items     []siteItem  `json:"items,omitempty"`
}

type siteAction struct {
	Label string `json:"label"`
	Route string `json:"route,omitempty"`
}

type siteItem struct {
	Title       string   `json:"title,omitempty"`
	Description string   `json:"description,omitempty"`
	Price       string   `json:"price,omitempty"`
	Route       string   `json:"route,omitempty"`
	Featured    bool     `json:"featured,omitempty"`
	Features    []string `json:"features,omitempty"`
}

var (
	ctaRoutePattern    = regexp.MustCompile(`sign-?up|register|join|contact|start|get-started|book|demo|waitlist`)
	contactFormPattern = regexp.MustCompile(`(?i)\b(contact|message|send|enquir|inquir|book|hire|reach)`)
)

func generateApp(spec Spec) string {
	site := buildSite(spec)
	var data bytes.Buffer
	encoder := json.NewEncoder(&data)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	_ = encoder.Encode(site)

	var b strings.Builder
	b.WriteString(`import "./styles.css";
import { createContext, useContext, useEffect, useRef, useState } from "react";

const INITIAL_ROUTE = "/";
`)
	b.WriteString(fmt.Sprintf("const APP_CLASS = %s;\n\n", jsString(appClass(spec))))
	b.WriteString("// Site content. Edit copy, items, and routes here; the components below render it.\n")
	b.WriteString("const SITE = ")
	b.WriteString(strings.TrimRight(data.String(), "\n"))
	b.WriteString(";\n")
	b.WriteString(appRuntime)
	return b.String()
}

func buildSite(spec Spec) siteData {
	routes := make(map[string]struct{}, len(spec.Pages))
	for _, page := range spec.Pages {
		routes[page.Route] = struct{}{}
	}
	validRoute := func(route string) string {
		if _, ok := routes[route]; ok {
			return route
		}
		return ""
	}
	action := func(label, route string) *siteAction {
		label = strings.TrimSpace(label)
		if label == "" {
			return nil
		}
		return &siteAction{Label: label, Route: validRoute(route)}
	}

	brand := spec.Project.Name
	for _, page := range spec.Pages {
		for _, section := range page.Sections {
			if section.Type == "navbar" && section.Title != "" {
				brand = section.Title
			}
		}
	}

	site := siteData{
		Brand:   brand,
		Eyebrow: eyebrowFor(themeClass(spec), brand),
		Pages:   make([]sitePage, 0, len(spec.Pages)),
	}
	ctaMarked := false
	for i, page := range spec.Pages {
		out := sitePage{Name: page.Name, Route: page.Route, Sections: []siteSection{}}
		if i > 0 && !ctaMarked && len(spec.Pages) > 1 && ctaRoutePattern.MatchString(page.Route) {
			out.CTA = true
			ctaMarked = true
		}
		for _, section := range page.Sections {
			if section.Type == "navbar" {
				continue
			}
			s := siteSection{
				Type:      section.Type,
				Title:     section.Title,
				Subtitle:  section.Subtitle,
				Primary:   action(section.PrimaryLabel, section.PrimaryRoute),
				Secondary: action(section.SecondaryLabel, section.SecondaryRoute),
			}
			switch section.Type {
			case "hero":
				s.Layout = heroLayout(section.Layout)
				if strings.HasPrefix(section.Image, "data:image/") {
					s.Image = section.Image
				}
			case "features":
				s.Layout = featureLayout(section.Layout)
			case "signup":
				if s.Title == "" {
					s.Title = "Create an account"
				}
				if s.Primary == nil {
					s.Primary = &siteAction{Label: "Create account"}
				}
				if contactFormPattern.MatchString(s.Title + " " + s.Primary.Label) {
					s.Variant = "contact"
				}
			}
			s.Items = siteItems(section, validRoute)
			out.Sections = append(out.Sections, s)
		}
		site.Pages = append(site.Pages, out)
	}
	return site
}

func siteItems(section Section, validRoute func(string) string) []siteItem {
	if len(section.Items) == 0 {
		return nil
	}
	featured := -1
	if section.Type == "pricing" {
		for i, item := range section.Items {
			if item.Featured {
				featured = i
				break
			}
		}
		if featured == -1 && len(section.Items) >= 3 {
			featured = len(section.Items) / 2
		}
	}
	items := make([]siteItem, 0, len(section.Items))
	for i, item := range section.Items {
		out := siteItem{
			Title:       item.Title,
			Description: item.Description,
			Price:       item.Price,
			Route:       validRoute(item.Route),
		}
		if section.Type == "pricing" {
			out.Featured = i == featured
			out.Features = featureList(item.Description)
			out.Description = ""
		}
		items = append(items, out)
	}
	return items
}

func appClass(spec Spec) string {
	classes := []string{"app", themeClass(spec)}
	if spec.Design.Density != "" {
		classes = append(classes, "density-"+spec.Design.Density)
	}
	accent := spec.Design.Accent
	if accent == "" {
		accent = defaultAccent(themeClass(spec))
	}
	classes = append(classes, "accent-"+accent)
	typeface := spec.Design.Type
	if typeface == "" && themeClass(spec) == "theme-portfolio" {
		typeface = "serif"
	}
	if typeface != "" {
		classes = append(classes, "type-"+typeface)
	}
	scheme := spec.Design.Scheme
	if scheme == "" {
		scheme = "light"
	}
	classes = append(classes, "scheme-"+scheme)
	return strings.Join(classes, " ")
}

func defaultAccent(theme string) string {
	switch theme {
	case "theme-dashboard":
		return "indigo"
	case "theme-portfolio":
		return "clay"
	case "theme-pricing":
		return "forest"
	default:
		return "violet"
	}
}

func themeClass(spec Spec) string {
	switch spec.Design.Mood {
	case "editorial":
		return "theme-portfolio"
	case "operational":
		return "theme-dashboard"
	case "product":
		return "theme-landing"
	case "commercial":
		return "theme-pricing"
	}
	hasStats := false
	pricingOnHome := false
	hasPricing := false
	for _, page := range spec.Pages {
		for _, section := range page.Sections {
			switch section.Type {
			case "stats":
				hasStats = true
			case "pricing":
				hasPricing = true
				if page.Route == "/" {
					pricingOnHome = true
				}
			}
		}
	}
	switch {
	case pricingOnHome:
		return "theme-pricing"
	case hasStats && !hasPricing:
		return "theme-dashboard"
	case !hasPricing:
		return "theme-portfolio"
	default:
		return "theme-landing"
	}
}

func eyebrow(theme string) string {
	return eyebrowFor(theme, "")
}

func eyebrowFor(theme, brand string) string {
	switch theme {
	case "theme-dashboard":
		return "Overview"
	case "theme-portfolio":
		return "Selected work"
	case "theme-pricing":
		return "Plans"
	default:
		if brand != "" {
			return "Introducing " + brand
		}
		return "Product"
	}
}

func heroLayout(layout string) string {
	switch layout {
	case "split", "centered", "statement":
		return layout
	default:
		return "statement"
	}
}

func featureLayout(layout string) string {
	switch layout {
	case "list", "bento", "cards":
		return layout
	default:
		return "cards"
	}
}

func featureList(description string) []string {
	parts := strings.Split(description, "|")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func jsString(value string) string {
	encoded, _ := json.Marshal(value)
	return string(encoded)
}

// appRuntime renders SITE. It is plain React with no dependencies so the
// preview runs in Sandpack and the exported project builds as-is.
const appRuntime = `
const SiteContext = createContext(null);
const useSite = () => useContext(SiteContext);

export default function App() {
  const [route, setRoute] = useState(INITIAL_ROUTE);
  const [toast, setToast] = useState(null);
  const [plan, setPlan] = useState(null);
  const [menuOpen, setMenuOpen] = useState(false);
  const toastTimer = useRef(0);
  const page = SITE.pages.find((item) => item.route === route) || SITE.pages[0];

  useEffect(() => () => window.clearTimeout(toastTimer.current), []);

  function go(next) {
    if (!next || !SITE.pages.some((item) => item.route === next)) {
      return;
    }
    setMenuOpen(false);
    setRoute(next);
    window.scrollTo({ top: 0, behavior: "smooth" });
  }

  function notify(message) {
    window.clearTimeout(toastTimer.current);
    setToast({ id: Date.now(), message });
    toastTimer.current = window.setTimeout(() => setToast(null), 2800);
  }

  return (
    <SiteContext.Provider value={{ route, go, notify, plan, setPlan }}>
      <div className={APP_CLASS}>
        <Nav menuOpen={menuOpen} setMenuOpen={setMenuOpen} />
        <main key={page.route} className="page">
          {page.sections.map((section, index) => (
            <Section key={index} section={section} />
          ))}
        </main>
        {toast ? (
          <div key={toast.id} className="toast" role="status">
            <Icon name="check" />
            {toast.message}
          </div>
        ) : null}
      </div>
    </SiteContext.Provider>
  );
}

function Section({ section }) {
  switch (section.type) {
    case "hero":
      return <Hero section={section} />;
    case "features":
      return <Features section={section} />;
    case "stats":
      return <Stats section={section} />;
    case "pricing":
      return <Pricing section={section} />;
    case "testimonials":
      return <Testimonials section={section} />;
    case "faq":
      return <Faq section={section} />;
    case "signup":
      return <Signup section={section} />;
    case "cta":
      return <Cta section={section} />;
    case "footer":
      return <Footer section={section} />;
    default:
      return null;
  }
}

function Nav({ menuOpen, setMenuOpen }) {
  const { route, go } = useSite();
  const [scrolled, setScrolled] = useState(false);
  const links = SITE.pages.filter((item) => !item.cta);
  const cta = SITE.pages.find((item) => item.cta);

  useEffect(() => {
    const onScroll = () => setScrolled(window.scrollY > 8);
    onScroll();
    window.addEventListener("scroll", onScroll, { passive: true });
    return () => window.removeEventListener("scroll", onScroll);
  }, []);

  return (
    <header className={"nav" + (scrolled ? " is-scrolled" : "") + (menuOpen ? " is-open" : "")}>
      <div className="nav-inner">
        <button type="button" className="brand" onClick={() => go("/")}>
          <span className="brand-mark" aria-hidden="true">{SITE.brand.charAt(0)}</span>
          {SITE.brand}
        </button>
        <nav className="links" aria-label="Main">
          {links.map((link) => (
            <button
              key={link.route}
              type="button"
              className={route === link.route ? "link active" : "link"}
              onClick={() => go(link.route)}
            >
              {link.name}
            </button>
          ))}
          {cta ? (
            <button type="button" className="btn btn-primary btn-sm nav-cta" onClick={() => go(cta.route)}>
              {cta.name}
            </button>
          ) : null}
        </nav>
        <button
          type="button"
          className="menu-toggle"
          aria-label="Menu"
          aria-expanded={menuOpen}
          onClick={() => setMenuOpen(!menuOpen)}
        >
          <span />
          <span />
        </button>
      </div>
    </header>
  );
}

function Reveal({ as: Tag = "section", className = "", children }) {
  const ref = useRef(null);
  const [shown, setShown] = useState(false);

  useEffect(() => {
    const node = ref.current;
    if (!node || !("IntersectionObserver" in window)) {
      setShown(true);
      return undefined;
    }
    const observer = new IntersectionObserver(
      (entries) => {
        if (entries.some((entry) => entry.isIntersecting)) {
          setShown(true);
          observer.disconnect();
        }
      },
      { threshold: 0.12 },
    );
    observer.observe(node);
    return () => observer.disconnect();
  }, []);

  return (
    <Tag ref={ref} className={"reveal " + (shown ? "is-in " : "") + className}>
      {children}
    </Tag>
  );
}

function SectionHead({ label, title, subtitle }) {
  if (!title && !subtitle) {
    return null;
  }
  return (
    <div className="section-head">
      {label ? <p className="section-label">{label}</p> : null}
      {title ? <h2>{title}</h2> : null}
      {subtitle ? <p>{subtitle}</p> : null}
    </div>
  );
}

function Action({ action, variant = "primary" }) {
  const { go, notify } = useSite();
  if (!action || !action.label) {
    return null;
  }
  return (
    <button
      type="button"
      className={"btn btn-" + variant}
      onClick={() =>
        action.route ? go(action.route) : notify(action.label + " is a prototype action")
      }
    >
      {action.label}
      {variant === "primary" ? <Icon name="arrow" /> : null}
    </button>
  );
}

function Hero({ section }) {
  const layout = section.layout || "statement";
  return (
    <Reveal className={"hero hero-" + layout}>
      <div className="hero-backdrop" aria-hidden="true" />
      <div className="hero-copy">
        <p className="eyebrow">
          <span className="eyebrow-tag">New</span>
          <span className="eyebrow-dot" aria-hidden="true" />
          {SITE.eyebrow}
        </p>
        <h1>
          <AccentTitle text={section.title} />
        </h1>
        {section.subtitle ? <p className="lead">{section.subtitle}</p> : null}
        <div className="actions">
          <Action action={section.primary} />
          <Action action={section.secondary} variant="ghost" />
        </div>
      </div>
      {section.image ? (
        <img className="hero-image" alt="" src={section.image} />
      ) : layout === "split" ? (
        <Showcase />
      ) : null}
    </Reveal>
  );
}

// Sets the last words of a headline in the accent face, like a pull quote.
function AccentTitle({ text }) {
  const words = (text || "").trim().split(/\s+/);
  if (words.length < 3) {
    return text;
  }
  const count = words.length > 5 ? 2 : 1;
  return (
    <>
      {words.slice(0, -count).join(" ")}{" "}
      <em className="accent-words">{words.slice(-count).join(" ")}</em>
    </>
  );
}

function Showcase() {
  const sections = SITE.pages.flatMap((page) => page.sections);
  const features = sections.find((section) => section.type === "features");
  const rows = ((features && features.items) || []).slice(0, 3);
  const bars = [42, 64, 50, 78, 62, 90, 72];
  return (
    <div className="showcase" aria-hidden="true">
      <div className="showcase-window">
        <div className="showcase-bar">
          <i />
          <i />
          <i />
          <span>{SITE.brand}</span>
        </div>
        <div className="showcase-body">
          <div className="showcase-chart">
            {bars.map((height, index) => (
              <span key={index} style={{ "--h": height + "%", "--i": index }} />
            ))}
          </div>
          {rows.map((row, index) => (
            <div key={index} className="showcase-row" style={{ "--i": index }}>
              <span className="showcase-check">
                <Icon name="check" />
              </span>
              <span>{row.title}</span>
            </div>
          ))}
        </div>
      </div>
      <div className="showcase-float">
        <span className="pulse" />
        Live preview
      </div>
    </div>
  );
}

const FEATURE_ICONS = ["spark", "layers", "bolt", "shield", "chart", "heart"];

function Features({ section }) {
  const layout = section.layout || "cards";
  const items = section.items || [];
  return (
    <Reveal className="section">
      <SectionHead label="Features" title={section.title} subtitle={section.subtitle} />
      <div className={"grid grid-" + layout + " stagger"}>
        {items.map((item, index) => (
          <article key={index} className="card feature" style={{ "--i": index }}>
            {layout === "list" ? (
              <span className="feature-index">{String(index + 1).padStart(2, "0")}</span>
            ) : (
              <span className="feature-icon">
                <Icon name={FEATURE_ICONS[index % FEATURE_ICONS.length]} />
              </span>
            )}
            <h3>{item.title}</h3>
            {item.description ? <p>{item.description}</p> : null}
          </article>
        ))}
      </div>
    </Reveal>
  );
}

function Stats({ section }) {
  const items = section.items || [];
  return (
    <Reveal className="section stats-section">
      <div className="stats stagger">
        {items.map((item, index) => (
          <div key={index} className="stat" style={{ "--i": index }}>
            <strong>
              <CountUp value={item.title} />
            </strong>
            <span>{item.description}</span>
            <div className="spark" aria-hidden="true">
              {[3, 5, 4, 7, 6, 8].map((height, bar) => (
                <i key={bar} style={{ "--h": (height + ((index + bar) % 3)) * 10 + "%" }} />
              ))}
            </div>
          </div>
        ))}
      </div>
    </Reveal>
  );
}

function CountUp({ value }) {
  const match = /^([^0-9]*)([0-9][0-9,]*(?:\.[0-9]+)?)(.*)$/.exec(value || "");
  const target = match ? parseFloat(match[2].replace(/,/g, "")) : 0;
  const decimals = match && match[2].includes(".") ? match[2].split(".")[1].length : 0;
  const [shown, setShown] = useState(0);

  useEffect(() => {
    if (!match) {
      return undefined;
    }
    let frame = 0;
    const start = performance.now();
    const tick = (now) => {
      const progress = Math.min(1, (now - start) / 1100);
      setShown(target * (1 - Math.pow(1 - progress, 3)));
      if (progress < 1) {
        frame = requestAnimationFrame(tick);
      }
    };
    frame = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(frame);
  }, [value]);

  if (!match) {
    return value;
  }
  const formatted = shown.toLocaleString(undefined, {
    minimumFractionDigits: decimals,
    maximumFractionDigits: decimals,
  });
  return match[1] + formatted + match[3];
}

function parsePrice(price) {
  const match = /([0-9]+(?:\.[0-9]+)?)/.exec(price || "");
  return match ? parseFloat(match[1]) : 0;
}

function Price({ price, yearly }) {
  const amount = parsePrice(price);
  if (amount <= 0 || /\/|per /i.test(price)) {
    return price;
  }
  const symbol = (/^[^0-9]*/.exec(price) || [""])[0];
  return (
    <>
      {yearly ? symbol + Math.round(amount * 10) : price}
      <span className="per">{yearly ? "/yr" : "/mo"}</span>
    </>
  );
}

function Pricing({ section }) {
  const { go, notify, plan, setPlan } = useSite();
  const [yearly, setYearly] = useState(false);
  const items = section.items || [];
  const canToggle = items.some((item) => parsePrice(item.price) > 0);

  function choose(item) {
    setPlan(item.title);
    notify(item.title + " plan selected");
    if (item.route) {
      go(item.route);
    }
  }

  return (
    <Reveal className="section pricing">
      <SectionHead label="Pricing" title={section.title} subtitle={section.subtitle} />
      {canToggle ? (
        <div className="billing" role="group" aria-label="Billing period">
          <button type="button" className={yearly ? "" : "is-active"} onClick={() => setYearly(false)}>
            Monthly
          </button>
          <button type="button" className={yearly ? "is-active" : ""} onClick={() => setYearly(true)}>
            Yearly <span className="save">2 months free</span>
          </button>
        </div>
      ) : null}
      <div className="grid grid-pricing stagger">
        {items.map((item, index) => {
          const selected = plan === item.title;
          const className = ["card", "price", item.featured ? "featured" : "", selected ? "is-selected" : ""]
            .filter(Boolean)
            .join(" ");
          return (
            <article key={index} className={className} style={{ "--i": index }}>
              {item.featured ? <span className="badge">Recommended</span> : null}
              <h3>{item.title}</h3>
              <p className="amount">
                <Price price={item.price} yearly={yearly} />
              </p>
              <ul>
                {(item.features || []).map((feature) => (
                  <li key={feature}>
                    <Icon name="check" />
                    {feature}
                  </li>
                ))}
              </ul>
              <button
                type="button"
                className={"btn btn-block " + (item.featured ? "btn-primary" : "btn-outline")}
                onClick={() => choose(item)}
              >
                {selected ? "Selected" : "Choose " + item.title}
              </button>
            </article>
          );
        })}
      </div>
    </Reveal>
  );
}

function initials(name) {
  return (name || "?")
    .split(",")[0]
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((part) => part.charAt(0).toUpperCase())
    .join("");
}

function Testimonials({ section }) {
  const items = section.items || [];
  return (
    <Reveal className="section">
      <SectionHead label="Testimonials" title={section.title} subtitle={section.subtitle} />
      <div className="grid grid-quotes stagger">
        {items.map((item, index) => {
          const [name, ...role] = (item.title || "").split(",");
          return (
            <figure key={index} className="card quote" style={{ "--i": index }}>
              <Icon name="quote" />
              <blockquote>{item.description}</blockquote>
              <figcaption>
                <span className="avatar">{initials(item.title)}</span>
                <span>
                  <strong>{name}</strong>
                  {role.length ? <small>{role.join(",").trim()}</small> : null}
                </span>
              </figcaption>
            </figure>
          );
        })}
      </div>
    </Reveal>
  );
}

function Faq({ section }) {
  const [open, setOpen] = useState(0);
  const items = section.items || [];
  return (
    <Reveal className="section faq-section">
      <SectionHead label="FAQ" title={section.title} subtitle={section.subtitle} />
      <div className="faq">
        {items.map((item, index) => {
          const isOpen = open === index;
          return (
            <div key={index} className={"faq-item" + (isOpen ? " is-open" : "")}>
              <button
                type="button"
                className="faq-q"
                aria-expanded={isOpen}
                onClick={() => setOpen(isOpen ? -1 : index)}
              >
                {item.title}
                <span className="faq-icon" aria-hidden="true" />
              </button>
              <div className="faq-a">
                <div>
                  <p>{item.description}</p>
                </div>
              </div>
            </div>
          );
        })}
      </div>
    </Reveal>
  );
}

function strength(password) {
  let score = 0;
  if (password.length >= 8) score += 1;
  if (password.length >= 12) score += 1;
  if (/[A-Z]/.test(password) && /[a-z]/.test(password)) score += 1;
  if (/[0-9]/.test(password) || /[^A-Za-z0-9]/.test(password)) score += 1;
  return score;
}

function Field({ label, error, children }) {
  return (
    <label className={"field" + (error ? " has-error" : "")}>
      <span>{label}</span>
      {children}
      {error ? <small className="field-error">{error}</small> : null}
    </label>
  );
}

function Signup({ section }) {
  const { plan, go, notify } = useSite();
  const contact = section.variant === "contact";
  const [values, setValues] = useState({ name: "", email: "", password: "", message: "" });
  const [touched, setTouched] = useState({});
  const [showPassword, setShowPassword] = useState(false);
  const [status, setStatus] = useState("idle");
  const errors = {
    name: values.name.trim() ? "" : "Enter your name",
    email: /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(values.email) ? "" : "Enter a valid email",
    password: contact || values.password.length >= 8 ? "" : "Use at least 8 characters",
    message: !contact || values.message.trim().length >= 10 ? "" : "Write at least a sentence",
  };
  const score = strength(values.password);

  function update(event) {
    setValues({ ...values, [event.target.name]: event.target.value });
  }

  function blur(event) {
    setTouched({ ...touched, [event.target.name]: true });
  }

  function submit(event) {
    event.preventDefault();
    setTouched({ name: true, email: true, password: true, message: true });
    if (Object.values(errors).some(Boolean)) {
      return;
    }
    setStatus("loading");
    window.setTimeout(() => {
      setStatus("done");
      notify(contact ? "Message sent" : "Account created");
    }, 900);
  }

  if (status === "done") {
    return (
      <Reveal className="section narrow">
        <div className="card success">
          <span className="success-icon">
            <Icon name="check" />
          </span>
          <h2>{contact ? "Thanks, " : "You're in, "}{values.name.trim().split(" ")[0]}</h2>
          <p>
            {contact
              ? "Your message is on its way. Expect a reply at " + values.email + "."
              : "Your " + SITE.brand + " account is ready" + (plan ? " on the " + plan + " plan." : ".")}
          </p>
          <button type="button" className="btn btn-primary" onClick={() => go("/")}>
            Back to home
            <Icon name="arrow" />
          </button>
        </div>
      </Reveal>
    );
  }

  return (
    <Reveal className="section narrow">
      <div className="card form-card">
        <h2>{section.title}</h2>
        {section.subtitle ? <p className="form-intro">{section.subtitle}</p> : null}
        {plan && !contact ? (
          <p className="plan-chip">
            Plan <strong>{plan}</strong>
          </p>
        ) : null}
        <form className="form" noValidate onSubmit={submit}>
          <Field label="Name" error={touched.name && errors.name}>
            <input name="name" autoComplete="name" value={values.name} onChange={update} onBlur={blur} />
          </Field>
          <Field label="Email" error={touched.email && errors.email}>
            <input type="email" name="email" autoComplete="email" value={values.email} onChange={update} onBlur={blur} />
          </Field>
          {contact ? (
            <Field label="Message" error={touched.message && errors.message}>
              <textarea name="message" rows={4} value={values.message} onChange={update} onBlur={blur} />
            </Field>
          ) : (
            <Field label="Password" error={touched.password && errors.password}>
              <div className="password">
                <input
                  type={showPassword ? "text" : "password"}
                  name="password"
                  autoComplete="new-password"
                  value={values.password}
                  onChange={update}
                  onBlur={blur}
                />
                <button type="button" className="password-toggle" onClick={() => setShowPassword(!showPassword)}>
                  {showPassword ? "Hide" : "Show"}
                </button>
              </div>
              {values.password ? (
                <div className="strength" data-score={score} aria-hidden="true">
                  <i />
                  <i />
                  <i />
                  <i />
                </div>
              ) : null}
            </Field>
          )}
          <button type="submit" className="btn btn-primary btn-block" disabled={status === "loading"}>
            {status === "loading" ? <span className="spinner" aria-hidden="true" /> : null}
            {status === "loading" ? "One moment" : section.primary.label}
          </button>
        </form>
      </div>
    </Reveal>
  );
}

function Cta({ section }) {
  return (
    <Reveal className="cta">
      <div className="cta-inner">
        <div className="cta-glow" aria-hidden="true" />
        <div>
          <h2>
            <AccentTitle text={section.title} />
          </h2>
          {section.subtitle ? <p>{section.subtitle}</p> : null}
        </div>
        <div className="actions">
          <Action action={section.primary} />
          <Action action={section.secondary} variant="ghost" />
        </div>
      </div>
    </Reveal>
  );
}

function Footer({ section }) {
  const { go } = useSite();
  return (
    <footer className="footer">
      <div className="footer-brand">
        <span className="brand-mark" aria-hidden="true">{SITE.brand.charAt(0)}</span>
        <div>
          <strong>{section.title || SITE.brand}</strong>
          {section.subtitle ? <p>{section.subtitle}</p> : null}
        </div>
      </div>
      <nav className="footer-links" aria-label="Footer">
        {SITE.pages.map((page) => (
          <button key={page.route} type="button" onClick={() => go(page.route)}>
            {page.name}
          </button>
        ))}
      </nav>
      <small>© {new Date().getFullYear()} {SITE.brand}</small>
    </footer>
  );
}

const ICON_PATHS = {
  arrow: "M5 12h14M13 6l6 6-6 6",
  check: "M5 12.5l4.5 4.5L19 7.5",
  spark: "M12 3v4M12 17v4M3 12h4M17 12h4M6.3 6.3l2.5 2.5M15.2 15.2l2.5 2.5M6.3 17.7l2.5-2.5M15.2 8.8l2.5-2.5",
  layers: "M12 3l9 5-9 5-9-5 9-5zM3 13l9 5 9-5",
  bolt: "M13 2L4 14h7l-1 8 9-12h-7l1-8z",
  shield: "M12 3l8 3v6c0 5-3.5 8-8 9-4.5-1-8-4-8-9V6l8-3z",
  chart: "M4 20V11M10 20V4M16 20v-6M2 20h20",
  heart: "M12 20s-7-4.4-7-10a4 4 0 0 1 7-2.6A4 4 0 0 1 19 10c0 5.6-7 10-7 10z",
  quote: "M7 7h4v4c0 3-1.6 5-4 6M14 7h4v4c0 3-1.6 5-4 6",
};

function Icon({ name }) {
  return (
    <svg
      className={"icon icon-" + name}
      viewBox="0 0 24 24"
      width="18"
      height="18"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d={ICON_PATHS[name]} />
    </svg>
  );
}
`
