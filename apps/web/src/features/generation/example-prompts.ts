import type { PageKind } from "./prompt-options";

export const examplePrompts: readonly {
  id: PageKind;
  label: string;
  blurb: string;
  text: string;
}[] = [
  {
    id: "landing",
    label: "Landing",
    blurb: "Product story, proof, and signup",
    text: "Build a landing page for Fieldnote, a notes app for researchers who lose a highlight before they can write the paragraph. The home page sells one action, Start a notebook: a clear headline, three capabilities (capture, link, cite), a short quote from a grad student, and a signup form. Pricing stays on a second page, with a free notebook and an $8 archive plan.",
  },
  {
    id: "dashboard",
    label: "Dashboard",
    blurb: "Dense numbers and next actions",
    text: "Build a dashboard for Harbor, the morning view for a studio lead juggling client work. Keep it dense: a dark bar, three numbers that matter today (active jobs, waiting on review, due this week), and a short list of projects with the next action on each.",
  },
  {
    id: "portfolio",
    label: "Portfolio",
    blurb: "An editorial index of work",
    text: "Build a portfolio for Mara Lin, an independent product designer. The home page should feel like a printed index: her name as a large serif headline, three projects (Fieldnotes, Lumen, Kin) as a simple list, and two short notes from collaborators. Contact is a second page with a short form.",
  },
  {
    id: "pricing",
    label: "Pricing",
    blurb: "Plans, FAQ, and a clear pick",
    text: "Build a pricing page for Northstar, a shared prototype workspace. Make it a direct comparison: a short headline, three plans with Studio recommended at $24, a two-question FAQ, and one signup form for the chosen plan.",
  },
];
