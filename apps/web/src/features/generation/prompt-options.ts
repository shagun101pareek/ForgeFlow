/**
 * Prompt helpers shared by every composer. The options a person picks are
 * appended as "Style:" and "Include:" lines: the OpenAI provider is told to
 * follow them, and the mock provider reads the same words.
 */

export type PageKind = "landing" | "dashboard" | "portfolio" | "pricing";

export type Scheme = "light" | "dark";
export type Accent = "violet" | "indigo" | "forest" | "clay" | "rose" | "ink";
export type Typeface = "sans" | "serif";
export type Density = "airy" | "compact";
export type SectionOption = "testimonials" | "faq" | "stats" | "pricing" | "signup";

export type PromptOptions = {
  scheme?: Scheme;
  accent?: Accent;
  type?: Typeface;
  density?: Density;
  sections: SectionOption[];
};

export const emptyPromptOptions: PromptOptions = { sections: [] };

export const ACCENTS: { id: Accent; label: string; swatch: string }[] = [
  { id: "violet", label: "Violet", swatch: "#7c3aed" },
  { id: "indigo", label: "Indigo", swatch: "#4f46e5" },
  { id: "forest", label: "Green", swatch: "#047857" },
  { id: "clay", label: "Orange", swatch: "#c2410c" },
  { id: "rose", label: "Rose", swatch: "#e11d48" },
  { id: "ink", label: "Mono", swatch: "#111827" },
];

export const SECTION_OPTIONS: { id: SectionOption; label: string }[] = [
  { id: "testimonials", label: "Testimonials" },
  { id: "faq", label: "FAQ" },
  { id: "stats", label: "Stats" },
  { id: "pricing", label: "Pricing" },
  { id: "signup", label: "Signup form" },
];

const accentWord: Record<Accent, string> = {
  violet: "violet accent",
  indigo: "indigo accent",
  forest: "green accent",
  clay: "orange accent",
  rose: "rose accent",
  ink: "monochrome ink accent",
};

const sectionWord: Record<SectionOption, string> = {
  testimonials: "testimonials",
  faq: "FAQ",
  stats: "stats",
  pricing: "pricing",
  signup: "signup form",
};

export function hasOptions(options: PromptOptions) {
  return Boolean(
    options.scheme ||
      options.accent ||
      options.type ||
      options.density ||
      options.sections.length,
  );
}

/** The labels of each chosen option, for chips under the composer. */
export function optionLabels(options: PromptOptions) {
  const labels: { key: string; label: string }[] = [];
  if (options.scheme) {
    labels.push({ key: "scheme", label: options.scheme === "dark" ? "Dark mode" : "Light mode" });
  }
  if (options.accent) {
    const accent = ACCENTS.find((item) => item.id === options.accent);
    labels.push({ key: "accent", label: `${accent?.label ?? options.accent} accent` });
  }
  if (options.type) {
    labels.push({ key: "type", label: options.type === "serif" ? "Serif headings" : "Sans headings" });
  }
  if (options.density) {
    labels.push({ key: "density", label: options.density === "compact" ? "Compact" : "Airy" });
  }
  for (const section of options.sections) {
    labels.push({
      key: `section:${section}`,
      label: SECTION_OPTIONS.find((item) => item.id === section)?.label ?? section,
    });
  }
  return labels;
}

export function removeOption(options: PromptOptions, key: string): PromptOptions {
  if (key.startsWith("section:")) {
    const section = key.slice("section:".length);
    return { ...options, sections: options.sections.filter((item) => item !== section) };
  }
  return { ...options, [key]: undefined };
}

/** Appends the chosen options to the prompt as directive lines. */
export function composePrompt(text: string, options: PromptOptions) {
  const body = stripDirectives(text);
  const style: string[] = [];
  if (options.scheme) {
    style.push(options.scheme === "dark" ? "dark mode" : "light mode");
  }
  if (options.accent) {
    style.push(accentWord[options.accent]);
  }
  if (options.type) {
    style.push(options.type === "serif" ? "serif headings" : "sans-serif headings");
  }
  if (options.density) {
    style.push(options.density === "compact" ? "compact spacing" : "airy, generous spacing");
  }
  const lines = [body];
  if (style.length) {
    lines.push("", `Style: ${style.join(", ")}.`);
  }
  if (options.sections.length) {
    if (!style.length) {
      lines.push("");
    }
    lines.push(`Include: ${options.sections.map((item) => sectionWord[item]).join(", ")}.`);
  }
  return lines.join("\n").trim();
}

const directivePattern = /^\s*(style|include)\s*:.*$/gim;

export function stripDirectives(text: string) {
  return text.replace(directivePattern, "").replace(/\n{3,}/g, "\n\n").trim();
}

export function inferKind(text: string): PageKind {
  const value = text.toLowerCase();
  if (/dashboard|admin|analytics|console|crm|tracker|internal tool/.test(value)) {
    return "dashboard";
  }
  if (/portfolio|personal site|case stud|resume|designer|photographer|artist/.test(value)) {
    return "portfolio";
  }
  if (/pricing page|plans page|compare plans/.test(value) || (/pricing/.test(value) && !/landing/.test(value))) {
    return "pricing";
  }
  return "landing";
}

const kindNoun: Record<PageKind, string> = {
  landing: "landing page",
  dashboard: "dashboard",
  portfolio: "portfolio",
  pricing: "pricing page",
};

const kindBrief: Record<PageKind, string> = {
  landing:
    "The home page sells one action: a clear outcome-first headline, three capabilities that each name how they work, a short quote from a real-sounding customer with their role, and a signup form. Pricing lives on a second page with two or three plans and one recommended.",
  dashboard:
    "Keep it dense and scannable: a top bar, three numbers that matter today, and a short list of items with the next action on each. A second page lists everything in more detail.",
  portfolio:
    "The home page should feel like a printed index: the name as a large headline, three selected projects as a simple list with one line each, and two short notes from collaborators. Contact is a second page with a short form.",
  pricing:
    "Make it a direct comparison: a short headline, three plans with the middle one recommended, a few short FAQ answers about switching and billing, and one signup form for the chosen plan.",
};

/**
 * Expands a short idea into a structured brief. Deterministic on purpose: it
 * adds the structure a good prompt has (subject, page type, sections, copy
 * rules) and keeps the person's own words as the subject.
 */
export function enhancePrompt(text: string) {
  const body = stripDirectives(text).trim();
  if (!body) {
    return body;
  }
  const kind = inferKind(body);
  const subject = body
    .replace(/^(please\s+)?(build|create|make|design|generate|draft)\s+(me\s+)?/i, "")
    .replace(/^(an?|the)\s+/i, "")
    .replace(/[.\s]+$/, "");
  const lead = /^(landing|dashboard|portfolio|pricing)/i.test(subject)
    ? `Build a ${subject}.`
    : `Build a ${kindNoun[kind]} for ${subject}.`;
  return `${lead} ${kindBrief[kind]} Write copy specific to this product: concrete headlines under eight words, named features, and button labels that say what happens next.`;
}

/** A short project name from a prompt: a named product if there is one. */
export function deriveProjectName(text: string) {
  const body = stripDirectives(text);
  const named = /\bfor\s+([A-Z][\w'&.-]*(?:\s+[A-Z][\w'&.-]*){0,2})/.exec(body);
  if (named && !/^(A|An|The|My|Our|AI)$/.test(named[1].split(/\s+/)[0])) {
    return named[1].replace(/[.,;:]+$/, "");
  }
  const words = body
    .replace(/^(please\s+)?(build|create|make|design|generate|draft)\s+(me\s+)?(an?\s+|the\s+)?/i, "")
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 4)
    .join(" ")
    .replace(/[.,;:!?]+$/, "");
  const name = words ? words.charAt(0).toUpperCase() + words.slice(1) : "Untitled design";
  return name.length > 60 ? `${name.slice(0, 57)}…` : name;
}

/**
 * One-tap edits for the design on the canvas. Each is sent as a plain edit
 * instruction, which both the model and the built-in generator understand.
 */
export const REFINEMENTS = [
  "Make it dark",
  "Make it light",
  "Serif headings",
  "Split hero",
  "Bento features",
  "More compact",
  "More breathing room",
  "Add testimonials",
  "Add FAQ",
  "Add stats",
] as const;

/** Reads the directive lines back into options, so a saved prompt reopens with its chips. */
export function parsePromptOptions(text: string): PromptOptions {
  const options: PromptOptions = { sections: [] };
  const style = /^\s*style\s*:(.*)$/im.exec(text)?.[1]?.toLowerCase() ?? "";
  const include = /^\s*include\s*:(.*)$/im.exec(text)?.[1]?.toLowerCase() ?? "";
  if (style.includes("dark mode")) options.scheme = "dark";
  if (style.includes("light mode")) options.scheme = "light";
  for (const [id, word] of Object.entries(accentWord) as [Accent, string][]) {
    if (style.includes(word)) options.accent = id;
  }
  if (style.includes("sans-serif headings")) options.type = "sans";
  else if (style.includes("serif headings")) options.type = "serif";
  if (style.includes("compact spacing")) options.density = "compact";
  if (style.includes("airy")) options.density = "airy";
  for (const [id, word] of Object.entries(sectionWord) as [SectionOption, string][]) {
    if (include.includes(word.toLowerCase())) options.sections.push(id);
  }
  return options;
}
