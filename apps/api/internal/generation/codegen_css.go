package generation

// appCSS is the generated site's design system. The app root carries one class
// from each group: theme-* (mood/structure), accent-*, scheme-* (light/dark),
// density-* and type-*. Everything else reads the custom properties they set.
const appCSS = `@import url("https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700;800&family=Fraunces:opsz,wght@9..144,400;9..144,500;9..144,600&family=Instrument+Serif:ital@0;1&display=swap");

/* ---------- Tokens ---------- */

.app {
  --bg: #fbfbfd;
  --bg-2: #f3f4f8;
  --surface: #ffffff;
  --surface-2: #f6f7fb;
  --text: #0f1222;
  --muted: #5b6275;
  --faint: #8a90a2;
  --border: #e6e8f0;
  --border-strong: #d3d7e3;
  --accent: #6d28d9;
  --accent-2: #db2777;
  --accent-ink: #ffffff;
  --accent-soft: rgba(109, 40, 217, 0.1);
  --accent-glow: rgba(109, 40, 217, 0.28);
  --radius: 18px;
  --radius-sm: 12px;
  --shadow: 0 1px 2px rgba(15, 18, 34, 0.04), 0 10px 28px rgba(15, 18, 34, 0.06);
  --shadow-lg: 0 28px 70px rgba(15, 18, 34, 0.16);
  --font-body: "Inter", ui-sans-serif, system-ui, -apple-system, sans-serif;
  --font-head: var(--font-body);
  --font-accent: "Instrument Serif", "Iowan Old Style", Georgia, serif;
  --head-weight: 700;
  --head-tracking: -0.035em;
  --section-gap: 104px;
  --hero-pad: 104px;
  --card-pad: 26px;
  --width: 1120px;
  min-height: 100vh;
  background: var(--bg);
  color: var(--text);
  font-family: var(--font-body);
  -webkit-font-smoothing: antialiased;
  overflow-x: clip;
}

.scheme-dark {
  --bg: #0a0b10;
  --bg-2: #0f1118;
  --surface: #13151e;
  --surface-2: #191c27;
  --text: #f2f3f7;
  --muted: #a3a9bb;
  --faint: #6f7589;
  --border: rgba(255, 255, 255, 0.08);
  --border-strong: rgba(255, 255, 255, 0.16);
  --shadow: 0 1px 0 rgba(255, 255, 255, 0.04) inset, 0 12px 32px rgba(0, 0, 0, 0.35);
  --shadow-lg: 0 32px 90px rgba(0, 0, 0, 0.6);
  color-scheme: dark;
}

.accent-indigo { --accent: #4f46e5; --accent-2: #0ea5e9; --accent-soft: rgba(79, 70, 229, 0.1); --accent-glow: rgba(79, 70, 229, 0.3); }
.accent-violet { --accent: #7c3aed; --accent-2: #ec4899; --accent-soft: rgba(124, 58, 237, 0.1); --accent-glow: rgba(124, 58, 237, 0.3); }
.accent-forest { --accent: #047857; --accent-2: #65a30d; --accent-soft: rgba(4, 120, 87, 0.1); --accent-glow: rgba(4, 120, 87, 0.28); }
.accent-clay { --accent: #c2410c; --accent-2: #d97706; --accent-soft: rgba(194, 65, 12, 0.1); --accent-glow: rgba(194, 65, 12, 0.26); }
.accent-rose { --accent: #e11d48; --accent-2: #f97316; --accent-soft: rgba(225, 29, 72, 0.1); --accent-glow: rgba(225, 29, 72, 0.28); }
.accent-ink { --accent: #111827; --accent-2: #6b7280; --accent-soft: rgba(17, 24, 39, 0.07); --accent-glow: rgba(17, 24, 39, 0.2); }

.scheme-dark.accent-indigo { --accent: #818cf8; --accent-2: #38bdf8; --accent-ink: #0b0d1a; --accent-soft: rgba(129, 140, 248, 0.14); --accent-glow: rgba(129, 140, 248, 0.35); }
.scheme-dark.accent-violet { --accent: #a78bfa; --accent-2: #f472b6; --accent-ink: #120b20; --accent-soft: rgba(167, 139, 250, 0.14); --accent-glow: rgba(167, 139, 250, 0.35); }
.scheme-dark.accent-forest { --accent: #34d399; --accent-2: #a3e635; --accent-ink: #04140e; --accent-soft: rgba(52, 211, 153, 0.13); --accent-glow: rgba(52, 211, 153, 0.3); }
.scheme-dark.accent-clay { --accent: #fb923c; --accent-2: #fbbf24; --accent-ink: #1c0d03; --accent-soft: rgba(251, 146, 60, 0.14); --accent-glow: rgba(251, 146, 60, 0.3); }
.scheme-dark.accent-rose { --accent: #fb7185; --accent-2: #fdba74; --accent-ink: #1f0509; --accent-soft: rgba(251, 113, 133, 0.14); --accent-glow: rgba(251, 113, 133, 0.32); }
.scheme-dark.accent-ink { --accent: #f4f4f5; --accent-2: #a1a1aa; --accent-ink: #09090b; --accent-soft: rgba(244, 244, 245, 0.1); --accent-glow: rgba(244, 244, 245, 0.18); }

.type-serif { --font-head: "Fraunces", "Iowan Old Style", Georgia, serif; --head-weight: 500; --head-tracking: -0.025em; }
.type-sans { --font-head: var(--font-body); }

.density-airy { --section-gap: 120px; --hero-pad: 120px; --card-pad: 28px; }
.density-compact { --section-gap: 44px; --hero-pad: 36px; --card-pad: 18px; }

/* ---------- Base ---------- */

* { box-sizing: border-box; }
body { margin: 0; }
button, input, textarea { font: inherit; color: inherit; }
button { cursor: pointer; }
::selection { background: var(--accent); color: var(--accent-ink); }
:focus-visible { outline: 2px solid var(--accent); outline-offset: 3px; border-radius: 6px; }

h1, h2, h3 {
  margin: 0;
  font-family: var(--font-head);
  font-weight: var(--head-weight);
  letter-spacing: var(--head-tracking);
  text-wrap: balance;
}
h1 { font-size: clamp(40px, 6.2vw, 72px); line-height: 1.02; }
h2 { font-size: clamp(28px, 3.6vw, 44px); line-height: 1.08; }
h3 { font-size: 18px; letter-spacing: -0.015em; line-height: 1.3; }
p { line-height: 1.65; }

/* flow-root stops a first section's top margin collapsing through the page. */
.page { display: flow-root; padding-bottom: 8px; animation: page-in 0.5s cubic-bezier(0.2, 0.7, 0.2, 1) both; }
.hero, .section, .cta, .footer {
  width: min(var(--width), 100% - 48px);
  margin-inline: auto;
}
.section { margin-top: var(--section-gap); }
.section-head { max-width: 640px; margin-bottom: 36px; }
.section-head p { margin: 14px 0 0; color: var(--muted); font-size: 17px; }
.narrow { max-width: 480px; }

/* ---------- Buttons ---------- */

.btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  height: 46px;
  padding: 0 20px;
  border-radius: 999px;
  border: 1px solid transparent;
  font-weight: 600;
  font-size: 15px;
  white-space: nowrap;
  transition: transform 0.18s ease, box-shadow 0.25s ease, background 0.2s ease, border-color 0.2s ease, opacity 0.2s;
}
.btn:active { transform: translateY(1px) scale(0.99); }
.btn:disabled { opacity: 0.7; cursor: progress; }
.btn .icon { transition: transform 0.2s ease; }
.btn:hover .icon-arrow { transform: translateX(3px); }
.btn-primary {
  background: var(--accent);
  color: var(--accent-ink);
  box-shadow: 0 10px 24px -8px var(--accent-glow), inset 0 1px 0 rgba(255, 255, 255, 0.18);
}
.btn-primary:hover { transform: translateY(-1px); box-shadow: 0 16px 34px -10px var(--accent-glow), inset 0 1px 0 rgba(255, 255, 255, 0.18); }
.btn-ghost, .btn-outline {
  background: var(--surface);
  color: var(--text);
  border-color: var(--border-strong);
}
.btn-ghost:hover, .btn-outline:hover { border-color: var(--accent); color: var(--accent); }
.btn-sm { height: 36px; padding: 0 14px; font-size: 14px; }
.btn-block { width: 100%; }

/* ---------- Nav ---------- */

.nav {
  position: sticky;
  top: 0;
  z-index: 20;
  border-bottom: 1px solid transparent;
  transition: background 0.25s ease, border-color 0.25s ease, backdrop-filter 0.25s ease;
}
.nav.is-scrolled, .nav.is-open {
  background: color-mix(in srgb, var(--bg) 78%, transparent);
  backdrop-filter: saturate(1.6) blur(14px);
  -webkit-backdrop-filter: saturate(1.6) blur(14px);
  border-bottom-color: var(--border);
}
.nav-inner {
  width: min(var(--width), 100% - 48px);
  margin: 0 auto;
  height: 68px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}
.brand {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  border: 0;
  background: none;
  padding: 0;
  font-family: var(--font-head);
  font-weight: 700;
  font-size: 17px;
  letter-spacing: -0.02em;
}
.brand-mark {
  display: inline-grid;
  place-items: center;
  width: 30px;
  height: 30px;
  border-radius: 9px;
  background: linear-gradient(135deg, var(--accent), var(--accent-2));
  color: #fff;
  font-size: 14px;
  font-weight: 800;
  font-family: var(--font-body);
  box-shadow: 0 6px 16px -6px var(--accent-glow);
}
.links { display: flex; align-items: center; gap: 4px; }
.link {
  border: 0;
  background: none;
  color: var(--muted);
  font-size: 14.5px;
  font-weight: 500;
  padding: 8px 12px;
  border-radius: 999px;
  transition: color 0.2s, background 0.2s;
}
.link:hover { color: var(--text); background: var(--surface-2); }
.link.active { color: var(--text); background: var(--accent-soft); }
.nav-cta { margin-left: 8px; }
.menu-toggle {
  display: none;
  width: 40px;
  height: 40px;
  border-radius: 10px;
  border: 1px solid var(--border);
  background: var(--surface);
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 5px;
}
.menu-toggle span { display: block; width: 16px; height: 2px; border-radius: 2px; background: var(--text); transition: transform 0.25s ease; }
.nav.is-open .menu-toggle span:first-child { transform: translateY(3.5px) rotate(45deg); }
.nav.is-open .menu-toggle span:last-child { transform: translateY(-3.5px) rotate(-45deg); }

/* ---------- Hero ---------- */

.hero { position: relative; padding: var(--hero-pad) 0 calc(var(--hero-pad) * 0.4); }
.hero-copy { min-width: 0; position: relative; z-index: 1; }
.hero h1 { max-width: 15ch; }
.lead { margin: 22px 0 0; max-width: 56ch; color: var(--muted); font-size: clamp(17px, 1.6vw, 20px); }
.eyebrow {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  margin: 0 0 22px;
  padding: 6px 12px 6px 10px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--muted);
  font-size: 13px;
  font-weight: 600;
  box-shadow: var(--shadow);
}
.eyebrow-dot { width: 7px; height: 7px; border-radius: 50%; background: var(--accent); box-shadow: 0 0 0 4px var(--accent-soft); }
.actions { display: flex; flex-wrap: wrap; gap: 12px; margin-top: 34px; }
.hero-image {
  display: block;
  width: 100%;
  max-height: 460px;
  object-fit: cover;
  border-radius: var(--radius);
  border: 1px solid var(--border);
  box-shadow: var(--shadow-lg);
}
.hero-statement .hero-image { margin-top: 56px; }
.hero-split {
  display: grid;
  grid-template-columns: minmax(0, 1.05fr) minmax(0, 0.95fr);
  gap: 56px;
  align-items: center;
}
.hero-centered { display: flex; flex-direction: column; align-items: center; text-align: center; }
.hero-centered h1, .hero-centered .lead { margin-left: auto; margin-right: auto; }
.hero-centered .actions { justify-content: center; }
.hero-centered .hero-image { order: -1; margin-bottom: 40px; }

/* Decorative product window for split heroes without an image. */
.showcase { position: relative; perspective: 1400px; }
.showcase::before {
  content: "";
  position: absolute;
  inset: 10% 6%;
  background: radial-gradient(closest-side, var(--accent-glow), transparent);
  filter: blur(40px);
}
.showcase-window {
  position: relative;
  border-radius: 20px;
  border: 1px solid var(--border);
  background: var(--surface);
  box-shadow: var(--shadow-lg);
  overflow: hidden;
  transform: rotateY(-8deg) rotateX(4deg);
  animation: float 7s ease-in-out infinite;
}
.showcase-bar { display: flex; align-items: center; gap: 6px; padding: 12px 14px; border-bottom: 1px solid var(--border); background: var(--surface-2); }
.showcase-bar i { width: 9px; height: 9px; border-radius: 50%; background: var(--border-strong); }
.showcase-bar span { margin-left: 8px; font-size: 12px; font-weight: 600; color: var(--faint); }
.showcase-body { padding: 20px; display: grid; gap: 12px; }
.showcase-chart {
  display: flex;
  align-items: flex-end;
  gap: 8px;
  height: 130px;
  padding: 14px;
  border-radius: 14px;
  background: linear-gradient(180deg, var(--accent-soft), transparent);
}
.showcase-chart span {
  flex: 1;
  height: var(--h);
  border-radius: 6px 6px 3px 3px;
  background: linear-gradient(180deg, var(--accent), var(--accent-2));
  transform-origin: bottom;
  animation: grow 0.9s cubic-bezier(0.2, 0.8, 0.2, 1) both;
  animation-delay: calc(var(--i) * 70ms + 200ms);
}
.showcase-row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 14px;
  border-radius: 12px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  font-size: 14px;
  font-weight: 500;
  animation: rise 0.6s ease both;
  animation-delay: calc(var(--i) * 120ms + 500ms);
}
.showcase-check { display: grid; place-items: center; width: 22px; height: 22px; border-radius: 7px; background: var(--accent); color: var(--accent-ink); }
.showcase-check .icon { width: 13px; height: 13px; }
.showcase-float {
  position: absolute;
  left: -18px;
  bottom: 28px;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 10px 14px;
  border-radius: 999px;
  background: var(--surface);
  border: 1px solid var(--border);
  box-shadow: var(--shadow-lg);
  font-size: 13px;
  font-weight: 600;
  animation: float 6s ease-in-out infinite reverse;
}
.pulse { width: 8px; height: 8px; border-radius: 50%; background: #22c55e; box-shadow: 0 0 0 0 rgba(34, 197, 94, 0.6); animation: pulse 1.8s infinite; }

/* ---------- Cards & grids ---------- */

.grid { display: grid; gap: 18px; }
.grid-cards { grid-template-columns: repeat(auto-fit, minmax(240px, 1fr)); }
.grid-bento { grid-template-columns: minmax(0, 1.35fr) minmax(0, 1fr); }
.grid-bento .card:first-child { grid-row: span 2; min-height: 260px; background: linear-gradient(160deg, var(--accent-soft), var(--surface) 60%); }
.grid-bento .card:first-child h3 { font-size: 24px; }
.grid-quotes { grid-template-columns: repeat(auto-fit, minmax(280px, 1fr)); }
.grid-pricing { grid-template-columns: repeat(auto-fit, minmax(250px, 1fr)); align-items: stretch; }

.card {
  position: relative;
  padding: var(--card-pad);
  border-radius: var(--radius);
  border: 1px solid var(--border);
  background: var(--surface);
  box-shadow: var(--shadow);
  transition: transform 0.25s ease, box-shadow 0.25s ease, border-color 0.25s ease;
}
.card p { margin: 8px 0 0; color: var(--muted); font-size: 15px; }
.feature:hover, .quote:hover { transform: translateY(-4px); box-shadow: var(--shadow-lg); border-color: var(--border-strong); }
.feature-icon {
  display: grid;
  place-items: center;
  width: 44px;
  height: 44px;
  margin-bottom: 18px;
  border-radius: 12px;
  background: var(--accent-soft);
  color: var(--accent);
  transition: transform 0.3s ease;
}
.feature:hover .feature-icon { transform: rotate(-6deg) scale(1.06); }
.feature-index { font-family: var(--font-head); color: var(--accent); font-weight: 600; font-size: 15px; }

.grid-list { gap: 0; }
.grid-list .card {
  display: grid;
  grid-template-columns: 56px minmax(160px, 260px) minmax(0, 1fr);
  gap: 8px 24px;
  align-items: baseline;
  padding: 24px 8px;
  border: 0;
  border-top: 1px solid var(--border);
  border-radius: 0;
  box-shadow: none;
  background: transparent;
}
.grid-list .card:last-child { border-bottom: 1px solid var(--border); }
.grid-list .card p { margin: 0; }
.grid-list .card:hover { background: var(--surface-2); transform: none; box-shadow: none; }

/* ---------- Stats ---------- */

.stats { display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 16px; }
.stat {
  position: relative;
  overflow: hidden;
  padding: 22px 22px 20px;
  border-radius: var(--radius);
  border: 1px solid var(--border);
  background: var(--surface);
  box-shadow: var(--shadow);
}
.stat strong { display: block; font-family: var(--font-head); font-size: 40px; font-weight: 700; letter-spacing: -0.04em; font-variant-numeric: tabular-nums; }
.stat > span { display: block; margin-top: 4px; color: var(--muted); font-size: 14px; font-weight: 500; }
.spark { display: flex; align-items: flex-end; gap: 4px; height: 34px; margin-top: 16px; }
.spark i { flex: 1; height: var(--h); border-radius: 3px; background: var(--accent); opacity: 0.22; transition: opacity 0.2s; }
.spark i:last-child { opacity: 1; }
.stat:hover .spark i { opacity: 0.5; }

/* ---------- Pricing ---------- */

.pricing .section-head { margin-inline: auto; text-align: center; }
.billing {
  display: flex;
  width: max-content;
  margin: -8px auto 32px;
  padding: 4px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: var(--surface-2);
}
.billing button {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  border: 0;
  background: none;
  padding: 8px 16px;
  border-radius: 999px;
  font-size: 14px;
  font-weight: 600;
  color: var(--muted);
  transition: background 0.2s, color 0.2s, box-shadow 0.2s;
}
.billing button.is-active { background: var(--surface); color: var(--text); box-shadow: var(--shadow); }
.save { padding: 2px 8px; border-radius: 999px; background: var(--accent-soft); color: var(--accent); font-size: 11.5px; }
.price { display: flex; flex-direction: column; gap: 4px; }
.price:hover { transform: translateY(-4px); box-shadow: var(--shadow-lg); }
.price .amount { margin: 10px 0 6px; font-family: var(--font-head); font-size: 44px; font-weight: 700; letter-spacing: -0.04em; color: var(--text); line-height: 1; }
.per { margin-left: 4px; font-family: var(--font-body); font-size: 15px; font-weight: 500; letter-spacing: 0; color: var(--faint); }
.price ul { list-style: none; padding: 0; margin: 14px 0 24px; display: grid; gap: 10px; flex: 1; }
.price li { display: flex; gap: 10px; align-items: flex-start; color: var(--muted); font-size: 15px; }
.price li .icon { flex: none; margin-top: 2px; color: var(--accent); width: 16px; height: 16px; }
.price.featured {
  border-color: transparent;
  background:
    linear-gradient(var(--surface), var(--surface)) padding-box,
    linear-gradient(135deg, var(--accent), var(--accent-2)) border-box;
  border: 1.5px solid transparent;
  box-shadow: 0 24px 60px -24px var(--accent-glow);
}
.price.is-selected { outline: 2px solid var(--accent); outline-offset: 3px; }
.badge {
  position: absolute;
  top: -12px;
  right: 20px;
  padding: 5px 11px;
  border-radius: 999px;
  background: linear-gradient(135deg, var(--accent), var(--accent-2));
  color: #fff;
  font-size: 12px;
  font-weight: 700;
  box-shadow: 0 8px 20px -6px var(--accent-glow);
}

/* ---------- Testimonials ---------- */

.quote { margin: 0; display: flex; flex-direction: column; gap: 18px; }
.quote > .icon { width: 28px; height: 28px; color: var(--accent); opacity: 0.7; }
.quote blockquote { margin: 0; font-size: 17px; line-height: 1.6; font-family: var(--font-head); font-weight: 400; letter-spacing: -0.01em; flex: 1; }
.quote figcaption { display: flex; align-items: center; gap: 12px; }
.quote figcaption strong { display: block; font-size: 14.5px; }
.quote figcaption small { display: block; color: var(--faint); font-size: 13px; margin-top: 2px; }
.avatar {
  display: grid;
  place-items: center;
  width: 40px;
  height: 40px;
  border-radius: 50%;
  background: linear-gradient(135deg, var(--accent), var(--accent-2));
  color: #fff;
  font-size: 14px;
  font-weight: 700;
}

/* ---------- FAQ ---------- */

.faq { display: grid; gap: 10px; max-width: 760px; }
.faq-item { border-radius: var(--radius-sm); border: 1px solid var(--border); background: var(--surface); transition: border-color 0.2s, box-shadow 0.2s; }
.faq-item.is-open { border-color: var(--border-strong); box-shadow: var(--shadow); }
.faq-q {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 18px 20px;
  border: 0;
  background: none;
  text-align: left;
  font-size: 16px;
  font-weight: 600;
}
.faq-icon { position: relative; flex: none; width: 14px; height: 14px; }
.faq-icon::before, .faq-icon::after { content: ""; position: absolute; left: 0; top: 6px; width: 14px; height: 2px; border-radius: 2px; background: var(--muted); transition: transform 0.3s ease; }
.faq-icon::after { transform: rotate(90deg); }
.is-open .faq-icon::after { transform: rotate(0deg); }
.faq-a { display: grid; grid-template-rows: 0fr; transition: grid-template-rows 0.35s ease; }
.is-open .faq-a { grid-template-rows: 1fr; }
.faq-a > div { overflow: hidden; }
.faq-a p { margin: 0; padding: 0 20px 18px; color: var(--muted); }

/* ---------- Forms ---------- */

.form-card { padding: 34px; box-shadow: var(--shadow-lg); }
.form-card h2 { font-size: 30px; }
.form-intro { margin: 10px 0 0; }
.plan-chip {
  display: inline-flex;
  gap: 6px;
  margin: 18px 0 0;
  padding: 6px 12px;
  border-radius: 999px;
  background: var(--accent-soft);
  color: var(--accent);
  font-size: 13.5px;
}
.form { display: grid; gap: 16px; margin-top: 26px; }
.field { display: grid; gap: 7px; font-size: 14px; font-weight: 600; }
.field input, .field textarea {
  width: 100%;
  padding: 12px 14px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border-strong);
  background: var(--bg);
  font-weight: 400;
  font-size: 15px;
  transition: border-color 0.2s, box-shadow 0.2s;
  resize: vertical;
}
.field input:focus, .field textarea:focus { outline: none; border-color: var(--accent); box-shadow: 0 0 0 4px var(--accent-soft); }
.field.has-error input, .field.has-error textarea { border-color: #e5484d; }
.field-error { color: #e5484d; font-weight: 500; font-size: 13px; animation: rise 0.25s ease both; }
.password { position: relative; }
.password input { padding-right: 70px; }
.password-toggle {
  position: absolute;
  right: 6px;
  top: 50%;
  transform: translateY(-50%);
  border: 0;
  background: var(--surface-2);
  color: var(--muted);
  border-radius: 8px;
  padding: 6px 10px;
  font-size: 12.5px;
  font-weight: 600;
}
.strength { display: grid; grid-template-columns: repeat(4, 1fr); gap: 4px; }
.strength i { height: 4px; border-radius: 4px; background: var(--border); transition: background 0.3s; }
.strength[data-score="1"] i:nth-child(-n + 1) { background: #e5484d; }
.strength[data-score="2"] i:nth-child(-n + 2) { background: #f59e0b; }
.strength[data-score="3"] i:nth-child(-n + 3) { background: #84cc16; }
.strength[data-score="4"] i { background: #22c55e; }
.spinner { width: 16px; height: 16px; border-radius: 50%; border: 2px solid currentColor; border-right-color: transparent; animation: spin 0.7s linear infinite; }
.success { text-align: center; padding: 44px 34px; box-shadow: var(--shadow-lg); animation: pop 0.45s cubic-bezier(0.2, 0.9, 0.3, 1.3) both; }
.success p { margin: 12px auto 26px; max-width: 34ch; }
.success-icon {
  display: grid;
  place-items: center;
  width: 60px;
  height: 60px;
  margin: 0 auto 20px;
  border-radius: 50%;
  background: linear-gradient(135deg, var(--accent), var(--accent-2));
  color: #fff;
  box-shadow: 0 14px 30px -10px var(--accent-glow);
}
.success-icon .icon { width: 28px; height: 28px; stroke-width: 2.5; }

/* ---------- CTA & footer ---------- */

.cta { margin-top: var(--section-gap); }
.cta-inner {
  position: relative;
  overflow: hidden;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 28px;
  padding: clamp(32px, 5vw, 56px);
  border-radius: calc(var(--radius) + 8px);
  background: #0b0b12;
  color: #fff;
  border: 1px solid rgba(255, 255, 255, 0.08);
  box-shadow: 0 40px 90px -40px var(--accent-glow);
}
.cta-glow {
  position: absolute;
  inset: 0;
  background:
    radial-gradient(60% 90% at 50% 130%, var(--accent-glow), transparent 70%),
    radial-gradient(40% 60% at 90% -10%, color-mix(in srgb, var(--accent-2) 35%, transparent), transparent 70%);
  pointer-events: none;
}
.cta-inner::after {
  content: "";
  position: absolute;
  inset: 0;
  background-image: radial-gradient(circle at 1px 1px, rgba(255, 255, 255, 0.12) 1px, transparent 0);
  background-size: 22px 22px;
  mask-image: linear-gradient(to bottom, #000, transparent 85%);
  pointer-events: none;
}
.cta .accent-words { background: linear-gradient(100deg, color-mix(in srgb, var(--accent) 60%, #fff), color-mix(in srgb, var(--accent-2) 60%, #fff)); -webkit-background-clip: text; background-clip: text; }
.cta-inner > * { position: relative; z-index: 1; }
.cta h2 { max-width: 20ch; font-size: clamp(30px, 4vw, 52px); letter-spacing: -0.04em; }
.cta p { margin: 10px 0 0; color: rgba(255, 255, 255, 0.7); max-width: 50ch; }
.cta .actions { margin-top: 0; }
.cta .btn-primary { background: #fff; color: #0f1222; box-shadow: 0 10px 30px -10px rgba(0, 0, 0, 0.35); }
.cta .btn-ghost { background: rgba(255, 255, 255, 0.12); color: #fff; border-color: rgba(255, 255, 255, 0.35); }
.cta .btn-ghost:hover { color: #fff; border-color: #fff; }

.footer {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  margin-top: var(--section-gap);
  padding: 32px 0 40px;
  border-top: 1px solid var(--border);
  color: var(--muted);
}
.footer-brand { display: flex; align-items: center; gap: 12px; }
.footer-brand strong { color: var(--text); }
.footer-brand p { margin: 2px 0 0; font-size: 14px; }
.footer-links { display: flex; flex-wrap: wrap; gap: 4px; }
.footer-links button { border: 0; background: none; color: var(--muted); padding: 6px 10px; border-radius: 8px; font-size: 14px; }
.footer-links button:hover { color: var(--text); background: var(--surface-2); }
.footer small { width: 100%; font-size: 13px; color: var(--faint); }

/* ---------- Toast ---------- */

.toast {
  position: fixed;
  left: 50%;
  bottom: 24px;
  z-index: 50;
  display: inline-flex;
  align-items: center;
  gap: 10px;
  padding: 12px 18px 12px 14px;
  border-radius: 999px;
  background: #0f1222;
  color: #fff;
  font-size: 14px;
  font-weight: 500;
  box-shadow: 0 20px 50px -12px rgba(0, 0, 0, 0.45);
  animation: toast-in 0.4s cubic-bezier(0.2, 0.9, 0.3, 1.2) both;
}
.scheme-dark .toast { background: #f2f3f7; color: #0f1222; }
.toast .icon { width: 18px; height: 18px; padding: 3px; border-radius: 50%; background: #22c55e; color: #fff; }

/* ---------- Signature details ---------- */

.accent-words {
  font-family: var(--font-accent);
  font-style: italic;
  font-weight: 400;
  letter-spacing: -0.01em;
  padding-right: 0.06em;
  background: linear-gradient(100deg, var(--accent), var(--accent-2));
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
}
.theme-dashboard .accent-words { font: inherit; letter-spacing: inherit; background: none; color: inherit; padding: 0; }
.theme-portfolio .accent-words { background: none; color: var(--accent); }

.eyebrow-tag {
  display: none;
  margin-left: -4px;
  padding: 2px 8px;
  border-radius: 999px;
  background: linear-gradient(120deg, var(--accent), var(--accent-2));
  color: #fff;
  font-size: 11px;
  font-weight: 700;
}

.section-label {
  margin: 0 0 14px;
  color: var(--accent);
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.18em;
  text-transform: uppercase;
}
.theme-dashboard .section-label { display: none; }
.pricing .section-label, .theme-pricing .section-label { text-align: center; }

/* A slow aurora behind product heroes. */
.hero-backdrop {
  display: none;
  position: absolute;
  z-index: 0;
  inset: -10% -20% 0 30%;
  pointer-events: none;
  background:
    radial-gradient(40% 50% at 30% 40%, var(--accent-glow), transparent 70%),
    radial-gradient(35% 45% at 70% 30%, color-mix(in srgb, var(--accent-2) 30%, transparent), transparent 70%);
  filter: blur(30px);
  opacity: 0.7;
  animation: aurora 14s ease-in-out infinite alternate;
}
.hero-centered .hero-backdrop, .hero-statement .hero-backdrop { inset: -10% 0 0; }
.hero > :not(.hero-backdrop) { position: relative; z-index: 1; }
@keyframes aurora { from { transform: translate3d(-4%, 0, 0) scale(1); } to { transform: translate3d(4%, 4%, 0) scale(1.12); } }

/* Feature tiles: gradient icon, gradient border on hover. */
.feature-icon {
  background: linear-gradient(135deg, var(--accent), var(--accent-2));
  color: #fff;
  box-shadow: 0 10px 22px -10px var(--accent-glow);
}
.feature:hover {
  border-color: transparent;
  background:
    linear-gradient(var(--surface), var(--surface)) padding-box,
    linear-gradient(135deg, var(--accent), var(--accent-2)) border-box;
}
.grid-bento .feature:first-child:hover {
  background:
    linear-gradient(160deg, color-mix(in srgb, var(--accent) 10%, var(--surface)), var(--surface) 60%) padding-box,
    linear-gradient(135deg, var(--accent), var(--accent-2)) border-box;
}
.theme-portfolio .feature-icon { background: none; color: var(--accent); box-shadow: none; }
.theme-portfolio .feature:hover { background: transparent; border-color: var(--text); }

/* ---------- Motion ---------- */

.reveal { opacity: 0; transform: translateY(18px); transition: opacity 0.7s ease, transform 0.7s cubic-bezier(0.2, 0.7, 0.2, 1); }
.reveal.is-in { opacity: 1; transform: none; }
.reveal .stagger > * { opacity: 0; }
.reveal.is-in .stagger > * { animation: rise 0.6s cubic-bezier(0.2, 0.7, 0.2, 1) both; animation-delay: calc(var(--i, 0) * 80ms + 120ms); }

@keyframes rise { from { opacity: 0; transform: translateY(14px); } to { opacity: 1; transform: none; } }
@keyframes page-in { from { opacity: 0; } to { opacity: 1; } }
@keyframes grow { from { transform: scaleY(0); } to { transform: scaleY(1); } }
@keyframes float { 0%, 100% { translate: 0 0; } 50% { translate: 0 -10px; } }
@keyframes pulse { 70% { box-shadow: 0 0 0 10px rgba(34, 197, 94, 0); } 100% { box-shadow: 0 0 0 0 rgba(34, 197, 94, 0); } }
@keyframes spin { to { transform: rotate(360deg); } }
@keyframes pop { from { opacity: 0; transform: scale(0.94); } to { opacity: 1; transform: none; } }
@keyframes toast-in { from { opacity: 0; transform: translate(-50%, 16px) scale(0.96); } to { opacity: 1; transform: translate(-50%, 0); } }
.toast { transform: translateX(-50%); }

@media (prefers-reduced-motion: reduce) {
  *, *::before, *::after { animation-duration: 0.01ms !important; animation-iteration-count: 1 !important; transition-duration: 0.01ms !important; }
  .reveal { opacity: 1; transform: none; }
  .reveal .stagger > * { opacity: 1; }
}

/* ---------- Mood: product (landing) ---------- */

.theme-landing { background: var(--bg); }
.theme-landing .page { position: relative; }
.theme-landing .page::before {
  content: "";
  position: absolute;
  inset: -68px 0 auto;
  height: 720px;
  z-index: 0;
  pointer-events: none;
  background:
    radial-gradient(600px 340px at 15% 10%, var(--accent-soft), transparent 70%),
    radial-gradient(520px 300px at 85% 0%, color-mix(in srgb, var(--accent-2) 14%, transparent), transparent 70%),
    linear-gradient(to bottom, transparent 60%, var(--bg)),
    radial-gradient(circle at 1px 1px, var(--border) 1px, transparent 0) 0 0 / 28px 28px;
  mask-image: linear-gradient(to bottom, #000 55%, transparent);
}
.theme-landing .page > * { position: relative; z-index: 1; }
.theme-landing .hero h1 { font-size: clamp(44px, 6.8vw, 84px); letter-spacing: -0.045em; line-height: 0.98; max-width: 14ch; }
.theme-landing .eyebrow-tag { display: inline-block; }
.theme-landing .eyebrow-dot { display: none; }
.theme-landing .hero-backdrop { display: block; }
.theme-landing .stat strong, .theme-pricing .stat strong {
  background: linear-gradient(120deg, var(--text) 20%, var(--accent));
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
}

/* ---------- Mood: operational (dashboard) ---------- */

.theme-dashboard { --radius: 12px; --radius-sm: 9px; --width: 1200px; background: var(--bg-2); }
.theme-dashboard .nav { background: #0b0d14; border-bottom-color: rgba(255, 255, 255, 0.06); }
.theme-dashboard .brand { color: #f4f5f8; }
.theme-dashboard .link { color: #9aa1b5; }
.theme-dashboard .link:hover { color: #fff; background: rgba(255, 255, 255, 0.06); }
.theme-dashboard .link.active { color: #fff; background: rgba(255, 255, 255, 0.1); }
.theme-dashboard .menu-toggle { background: transparent; border-color: rgba(255, 255, 255, 0.14); }
.theme-dashboard .menu-toggle span { background: #fff; }
.theme-dashboard .nav.is-open { background: #0b0d14; }
.theme-dashboard .hero { padding: 40px 0 8px; display: flex; flex-wrap: wrap; align-items: flex-end; justify-content: space-between; gap: 20px; }
.theme-dashboard .hero h1 { font-size: clamp(28px, 3.2vw, 36px); max-width: none; letter-spacing: -0.03em; }
.theme-dashboard .lead { font-size: 15.5px; margin-top: 8px; }
.theme-dashboard .eyebrow { margin-bottom: 14px; box-shadow: none; }
.theme-dashboard .actions { margin-top: 0; }
.theme-dashboard .btn { height: 40px; border-radius: 10px; font-size: 14px; }
.theme-dashboard .section { margin-top: 28px; }
.theme-dashboard .section-head { margin-bottom: 14px; }
.theme-dashboard .section-head h2 { font-size: 20px; letter-spacing: -0.02em; }
.theme-dashboard .section-head p { font-size: 14.5px; margin-top: 4px; }
.theme-dashboard .stats-section { margin-top: 24px; }
.theme-dashboard .stat { border-top: 3px solid var(--accent); }
.theme-dashboard .grid-list {
  border-radius: var(--radius);
  border: 1px solid var(--border);
  background: var(--surface);
  box-shadow: var(--shadow);
  overflow: hidden;
}
.theme-dashboard .grid-list .card { padding: 16px 20px; border-top: 1px solid var(--border); }
.theme-dashboard .grid-list .card:first-child { border-top: 0; }
.theme-dashboard .grid-list .card:last-child { border-bottom: 0; }
.theme-dashboard .cta-inner { padding: 28px 32px; }
.theme-dashboard .cta h2 { font-size: 24px; }
.theme-dashboard.scheme-dark .nav { background: #07080c; }

/* ---------- Mood: editorial (portfolio) ---------- */

.theme-portfolio { --radius: 4px; --radius-sm: 4px; --shadow: none; }
.theme-portfolio.scheme-light { --bg: #f6f1e9; --bg-2: #efe8dc; --surface: #fbf8f3; --surface-2: #f1ebe1; --border: #ddd2c1; --border-strong: #c9bba6; --text: #1d1813; --muted: #6b5f52; --faint: #988a79; }
.theme-portfolio .nav.is-scrolled { background: color-mix(in srgb, var(--bg) 88%, transparent); }
.theme-portfolio .brand-mark { border-radius: 50%; }
.theme-portfolio .link { border-radius: 0; padding-inline: 4px; margin-left: 14px; background: none; }
.theme-portfolio .link.active, .theme-portfolio .link:hover { background: none; color: var(--text); text-decoration: underline; text-underline-offset: 6px; }
.theme-portfolio h1 { font-size: clamp(54px, 9.5vw, 124px); line-height: 0.94; max-width: 12ch; }
.theme-portfolio .eyebrow { border: 0; background: none; box-shadow: none; padding: 0; text-transform: uppercase; letter-spacing: 0.16em; font-size: 12px; color: var(--accent); }
.theme-portfolio .eyebrow-dot { box-shadow: none; }
.theme-portfolio .btn { border-radius: 0; }
.theme-portfolio .btn-primary { box-shadow: none; background: var(--text); color: var(--bg); }
.theme-portfolio .card { background: transparent; box-shadow: none; }
.theme-portfolio .feature:hover, .theme-portfolio .quote:hover { transform: none; box-shadow: none; border-color: var(--text); }
.theme-portfolio .grid-list h3 { font-size: clamp(24px, 3vw, 34px); font-family: var(--font-head); font-weight: 500; }
.theme-portfolio .grid-list .card:hover h3 { color: var(--accent); }
.theme-portfolio .grid-list .card { transition: background 0.2s, padding 0.3s ease; }
.theme-portfolio .grid-list .card:hover { background: transparent; padding-left: 16px; }
.theme-portfolio .quote blockquote { font-size: 21px; font-style: italic; }
.theme-portfolio .avatar, .theme-portfolio .badge, .theme-portfolio .success-icon { background: var(--text); color: var(--bg); }
.theme-portfolio .cta-inner { background: var(--text); color: var(--bg); border-radius: 0; box-shadow: none; }
.theme-portfolio .cta-inner::after, .theme-portfolio .cta-glow { display: none; }
.theme-portfolio .cta p { color: color-mix(in srgb, var(--bg) 75%, transparent); }
.theme-portfolio .cta .btn-primary { background: var(--bg); color: var(--text); }
.theme-portfolio .form-card { box-shadow: none; }

/* ---------- Mood: commercial (pricing) ---------- */

.theme-pricing .page { background: radial-gradient(900px 420px at 50% -10%, var(--accent-soft), transparent 70%); }
.theme-pricing .hero, .theme-pricing .section-head { text-align: center; margin-left: auto; margin-right: auto; }
.theme-pricing .hero { display: flex; flex-direction: column; align-items: center; }
.theme-pricing .hero h1, .theme-pricing .lead { margin-left: auto; margin-right: auto; }
.theme-pricing .actions { justify-content: center; }
.theme-pricing .faq { margin-inline: auto; }
.theme-pricing .price.featured { transform: translateY(-12px); }
.theme-pricing .price.featured:hover { transform: translateY(-16px); }

/* ---------- Responsive ---------- */

@media (max-width: 860px) {
  .hero-split { grid-template-columns: 1fr; gap: 48px; }
  .showcase-window { transform: none; }
  .grid-bento { grid-template-columns: 1fr; }
  .grid-bento .card:first-child { grid-row: auto; min-height: 0; }
}

@media (max-width: 720px) {
  .menu-toggle { display: inline-flex; }
  .links {
    position: absolute;
    top: 68px;
    left: 0;
    right: 0;
    flex-direction: column;
    align-items: stretch;
    gap: 2px;
    padding: 10px 16px 16px;
    background: var(--bg);
    border-bottom: 1px solid var(--border);
    box-shadow: var(--shadow-lg);
    opacity: 0;
    transform: translateY(-8px);
    pointer-events: none;
    transition: opacity 0.2s ease, transform 0.2s ease;
  }
  .theme-dashboard .links { background: #0b0d14; }
  .nav.is-open .links { opacity: 1; transform: none; pointer-events: auto; }
  .link { text-align: left; padding: 12px; }
  .theme-portfolio .link { margin-left: 0; }
  .nav-cta { margin: 8px 0 0; }
  .grid-list .card { grid-template-columns: 1fr; gap: 6px; }
  .theme-pricing .price.featured, .theme-pricing .price.featured:hover { transform: none; }
  .showcase-float { left: 8px; }
  .cta-inner { flex-direction: column; align-items: flex-start; }
}
`
