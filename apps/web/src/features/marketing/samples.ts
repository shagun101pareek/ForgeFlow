import type { PageKind } from "@/features/generation/prompt-options";

/**
 * Real projects generated with ForgeFlow, captured from their exported builds.
 * Screenshots live in /public/samples (1280px wide, full page height).
 */
export const samples: readonly {
  kind: PageKind;
  label: string;
  business: string;
  blurb: string;
  src: string;
  width: number;
  height: number;
  prompt: string;
}[] = [
  {
    kind: "landing",
    label: "Landing",
    business: "Ember & Oak",
    blurb: "A coffee roaster's subscription page",
    src: "/samples/landing.webp",
    width: 1280,
    height: 2191,
    prompt:
      "A landing page for Ember & Oak, a small-batch coffee roaster that ships fresh beans every two weeks. Warm light theme with a clay accent and serif headings. Hero with 'Start a subscription', three features (roasted to order, pick your grind, pause anytime), a testimonial, and an FAQ.",
  },
  {
    kind: "dashboard",
    label: "Dashboard",
    business: "Brightsmile Clinic",
    blurb: "A dental front desk, at a glance",
    src: "/samples/dashboard.webp",
    width: 1280,
    height: 786,
    prompt:
      "A dashboard for Brightsmile, a dental clinic front desk. Dark theme, compact. Stats for today's patients, open slots, and unpaid invoices, plus a list of today's appointments with the next action on each.",
  },
  {
    kind: "portfolio",
    label: "Portfolio",
    business: "Studio Halden",
    blurb: "An architecture practice's index",
    src: "/samples/portfolio.webp",
    width: 1280,
    height: 1802,
    prompt:
      "A portfolio for Studio Halden, a two-person architecture practice in Copenhagen. Light theme, ink accent, serif headings, airy. Their name as a large headline, four projects as an index list, a short note about the studio, and a contact form.",
  },
  {
    kind: "pricing",
    label: "Pricing",
    business: "Loop",
    blurb: "Plans for a podcast editing tool",
    src: "/samples/pricing.webp",
    width: 1280,
    height: 2146,
    prompt:
      "A pricing page for Loop, a podcast editing tool. Light theme with a forest green accent. Three plans (Hobby free, Creator $12, Network $39) with Creator recommended, a monthly/yearly toggle, and an FAQ.",
  },
];
