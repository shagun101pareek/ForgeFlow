"use client";

import {
  ArrowRight,
  Code2,
  Download,
  GitBranch,
  History,
  Layers,
  MousePointerClick,
  Palette,
  Sparkles,
} from "lucide-react";
import Image from "next/image";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";

import { Button } from "@/components/ui/button";
import { ThemeToggle } from "@/components/theme-toggle";
import { Wordmark } from "@/components/wordmark";
import { HomeActions } from "@/features/auth/home-actions";
import { examplePrompts } from "@/features/generation/example-prompts";
import { PromptComposer } from "@/features/generation/prompt-composer";
import {
  emptyPromptOptions,
  type PromptOptions,
} from "@/features/generation/prompt-options";
import { savePendingPrompt } from "@/lib/pending-prompt";
import { cn } from "@/lib/utils";

import { samples } from "./samples";

export function Landing() {
  const router = useRouter();
  const [prompt, setPrompt] = useState("");
  const [options, setOptions] = useState<PromptOptions>(emptyPromptOptions);

  function start(finalPrompt: string) {
    savePendingPrompt(finalPrompt);
    router.push("/signup");
  }

  function pickTemplate(text: string) {
    setPrompt(text);
    window.scrollTo({ top: 0, behavior: "smooth" });
  }

  return (
    <div className="relative flex flex-1 flex-col overflow-x-clip">
      <div aria-hidden="true" className="pointer-events-none absolute inset-x-0 top-0 h-[900px] bg-hero-glow" />
      <div
        aria-hidden="true"
        className="pointer-events-none absolute inset-x-0 top-0 h-[700px] bg-dot-grid bg-transparent opacity-60 [mask-image:radial-gradient(ellipse_60%_60%_at_50%_0%,#000,transparent)]"
      />

      <header className="sticky top-0 z-30 border-b border-transparent bg-background/60 backdrop-blur-xl supports-[backdrop-filter]:bg-background/40">
        <div className="mx-auto flex h-16 w-full max-w-6xl items-center gap-6 px-5">
          <Wordmark />
          <nav className="hidden items-center gap-1 text-sm text-muted-foreground md:flex">
            <a href="#templates" className="rounded-full px-3 py-1.5 transition-colors hover:bg-muted hover:text-foreground">
              Templates
            </a>
            <a href="#how" className="rounded-full px-3 py-1.5 transition-colors hover:bg-muted hover:text-foreground">
              How it works
            </a>
            <a href="#features" className="rounded-full px-3 py-1.5 transition-colors hover:bg-muted hover:text-foreground">
              Features
            </a>
          </nav>
          <div className="ml-auto flex items-center gap-1.5">
            <ThemeToggle />
            <HomeActions />
          </div>
        </div>
      </header>

      <main className="relative flex flex-col">
        <section className="mx-auto flex w-full max-w-4xl flex-col items-center px-5 pt-16 pb-10 text-center sm:pt-24">
          <span className="inline-flex animate-fade-up items-center gap-2 rounded-full border bg-card/80 py-1 pr-3 pl-1 text-xs font-medium text-muted-foreground shadow-sm backdrop-blur">
            <span className="rounded-full bg-brand-gradient px-2 py-0.5 text-[11px] font-semibold text-white">New</span>
            Style controls, refine chips, and device previews
          </span>
          <h1 className="mt-6 animate-fade-up text-5xl leading-[1.02] font-semibold tracking-[-0.04em] text-balance [animation-delay:80ms] sm:text-7xl">
            Describe it.{" "}
            <span className="font-serif-accent text-brand-gradient animate-gradient-pan pr-2">
              Click through it.
            </span>
          </h1>
          <p className="mt-6 max-w-2xl animate-fade-up text-base leading-7 text-muted-foreground [animation-delay:160ms] sm:text-lg">
            ForgeFlow turns a prompt into a multi-page, interactive React prototype.
            Refine it in plain words, inspect the source, and ship it to GitHub.
          </p>

          <div className="mt-10 w-full max-w-2xl animate-fade-up [animation-delay:240ms]">
            <PromptComposer
              value={prompt}
              onChange={setPrompt}
              options={options}
              onOptionsChange={setOptions}
              onSubmit={start}
              submitLabel="Generate"
            />
            <div className="mt-4 flex flex-wrap items-center justify-center gap-2">
              <span className="text-xs text-muted-foreground">Try</span>
              {examplePrompts.map((example) => (
                <button
                  key={example.id}
                  type="button"
                  onClick={() => setPrompt(example.text)}
                  className="rounded-full border bg-card/70 px-3 py-1 text-xs font-medium text-muted-foreground shadow-xs backdrop-blur transition-all hover:-translate-y-0.5 hover:border-primary/40 hover:text-foreground"
                >
                  {example.label}
                </button>
              ))}
            </div>
          </div>
        </section>

        <section className="mx-auto w-full max-w-6xl px-5 pb-24">
          <HeroDemo />
        </section>

        <section id="templates" className="scroll-mt-20 border-t bg-muted/30 py-24">
          <div className="mx-auto w-full max-w-6xl px-5">
            <SectionHeading
              eyebrow="Templates"
              title="Start from a layout"
              text="Each one is a full brief. Pick one, change the names, and generate."
            />
            <ul className="mt-12 grid gap-5 sm:grid-cols-2 lg:grid-cols-4">
              {samples.map((sample, index) => (
                <li key={sample.kind} className="animate-fade-up" style={{ animationDelay: `${index * 70}ms` }}>
                  <button
                    type="button"
                    onClick={() => pickTemplate(sample.prompt)}
                    className="group flex h-full w-full flex-col gap-4 rounded-2xl border bg-card p-3 text-left shadow-sm transition-all duration-300 hover:-translate-y-1 hover:border-primary/30 hover:shadow-xl hover:shadow-violet-500/10"
                  >
                    <SampleFrame sample={sample} className="transition-transform duration-500 group-hover:scale-[1.02]" />
                    <div className="px-1 pb-1">
                      <p className="flex items-center justify-between font-semibold">
                        {sample.business}
                        <ArrowRight className="size-4 -translate-x-1 text-muted-foreground opacity-0 transition-all group-hover:translate-x-0 group-hover:opacity-100" />
                      </p>
                      <p className="mt-1 text-sm text-muted-foreground">{sample.blurb}</p>
                    </div>
                  </button>
                </li>
              ))}
            </ul>
          </div>
        </section>

        <section id="how" className="scroll-mt-20 py-24">
          <div className="mx-auto w-full max-w-6xl px-5">
            <SectionHeading eyebrow="How it works" title="From sentence to shippable in three steps" />
            <ol className="mt-14 grid gap-5 md:grid-cols-3">
              {[
                {
                  icon: Sparkles,
                  title: "Describe",
                  text: "Write what you want, or hit Enhance to turn a one-liner into a structured brief. Pick a theme, accent, and sections if you care.",
                },
                {
                  icon: MousePointerClick,
                  title: "Click through & refine",
                  text: "The preview is a real app: navigate pages, submit forms, toggle billing. Say what to change and every version is kept.",
                },
                {
                  icon: GitBranch,
                  title: "Own the code",
                  text: "Edit the React source in place, download a Vite project, or publish it straight to a GitHub repository.",
                },
              ].map((step, index) => (
                <li key={step.title} className="relative rounded-2xl border bg-card p-6 shadow-sm">
                  <span className="absolute top-6 right-6 font-serif-accent text-4xl text-muted-foreground/30">
                    0{index + 1}
                  </span>
                  <span className="grid size-11 place-items-center rounded-xl bg-accent text-accent-foreground">
                    <step.icon className="size-5" />
                  </span>
                  <h3 className="mt-5 text-lg font-semibold">{step.title}</h3>
                  <p className="mt-2 text-sm leading-6 text-muted-foreground">{step.text}</p>
                </li>
              ))}
            </ol>
          </div>
        </section>

        <section id="features" className="scroll-mt-20 border-t bg-muted/30 py-24">
          <div className="mx-auto w-full max-w-6xl px-5">
            <SectionHeading eyebrow="Features" title="Everything between the idea and the repo" />
            <ul className="mt-14 grid gap-px overflow-hidden rounded-2xl border bg-border sm:grid-cols-2 lg:grid-cols-3">
              {[
                { icon: Layers, title: "Multi-page prototypes", text: "Navigation, forms, pricing toggles, and accordions that actually work." },
                { icon: Palette, title: "Style controls", text: "Light or dark, six accents, serif or sans, airy or compact." },
                { icon: History, title: "Version history", text: "Every prompt is a version. Open any of them, or discard what you don't need." },
                { icon: Code2, title: "Editable source", text: "Readable React with the content in one data object. Edit and save as a new version." },
                { icon: MousePointerClick, title: "Device previews", text: "Check the layout on desktop, tablet, and phone widths without leaving the canvas." },
                { icon: Download, title: "Export & publish", text: "Download a ready-to-run project or push it to GitHub with your token." },
              ].map((feature) => (
                <li key={feature.title} className="group bg-card p-6 transition-colors hover:bg-background">
                  <feature.icon className="size-5 text-primary transition-transform group-hover:scale-110" />
                  <h3 className="mt-4 font-semibold">{feature.title}</h3>
                  <p className="mt-1.5 text-sm leading-6 text-muted-foreground">{feature.text}</p>
                </li>
              ))}
            </ul>
          </div>
        </section>

        <section className="px-5 py-24">
          <div className="relative mx-auto max-w-5xl overflow-hidden rounded-3xl bg-zinc-950 px-6 py-16 text-center text-white shadow-2xl sm:px-16">
            <div aria-hidden="true" className="absolute inset-0 bg-[radial-gradient(ellipse_60%_80%_at_50%_120%,rgba(168,85,247,0.55),transparent_70%)]" />
            <div aria-hidden="true" className="absolute inset-0 bg-[radial-gradient(circle_at_1px_1px,rgba(255,255,255,0.12)_1px,transparent_0)] [background-size:22px_22px] [mask-image:linear-gradient(to_bottom,#000,transparent)]" />
            <div className="relative">
              <h2 className="text-4xl font-semibold tracking-[-0.035em] text-balance sm:text-5xl">
                Your next interface is{" "}
                <span className="font-serif-accent bg-gradient-to-r from-violet-300 via-fuchsia-300 to-amber-200 bg-clip-text text-transparent">
                  one sentence away.
                </span>
              </h2>
              <p className="mx-auto mt-4 max-w-lg text-zinc-400">
                Create a free account and generate your first prototype in under a minute.
              </p>
              <div className="mt-8 flex flex-wrap justify-center gap-3">
                <Button
                  nativeButton={false}
                  render={<Link href="/signup" />}
                  className="h-11 rounded-full bg-white px-6 text-zinc-950 hover:bg-zinc-200"
                >
                  Start designing
                  <ArrowRight data-icon="inline-end" />
                </Button>
                <Button
                  variant="outline"
                  nativeButton={false}
                  render={<a href="#templates" />}
                  className="h-11 rounded-full border-white/20 bg-white/5 px-6 text-white hover:bg-white/10 hover:text-white dark:border-white/20 dark:bg-white/5"
                >
                  Browse templates
                </Button>
              </div>
            </div>
          </div>
        </section>
      </main>

      <footer className="border-t">
        <div className="mx-auto flex w-full max-w-6xl flex-wrap items-center justify-between gap-4 px-5 py-8 text-sm text-muted-foreground">
          <Wordmark />
          <p>Prompt → spec → React → live preview.</p>
        </div>
      </footer>
    </div>
  );
}

function SectionHeading({ eyebrow, title, text }: { eyebrow: string; title: string; text?: string }) {
  return (
    <div className="mx-auto max-w-2xl text-center">
      <p className="text-xs font-semibold tracking-[0.2em] text-primary uppercase">{eyebrow}</p>
      <h2 className="mt-3 text-3xl font-semibold tracking-[-0.035em] text-balance sm:text-5xl">{title}</h2>
      {text ? <p className="mt-4 text-muted-foreground">{text}</p> : null}
    </div>
  );
}

const DEMO = samples.map((sample) => ({
  prompt: firstSentence(sample.prompt),
  title: sample.business,
  src: sample.src,
  width: sample.width,
  height: sample.height,
}));

/** A looping, purely visual demo of the editor: a prompt types, a page builds. */
function HeroDemo() {
  const [step, setStep] = useState(0);
  const [typed, setTyped] = useState(0);
  const current = DEMO[step % DEMO.length];
  const done = typed >= current.prompt.length;

  useEffect(() => {
    const id = window.setTimeout(
      () => {
        if (!done) {
          setTyped((value) => value + 1);
          return;
        }
        setTyped(0);
        setStep((value) => value + 1);
      },
      done ? 3600 : 28,
    );
    return () => window.clearTimeout(id);
  }, [done, typed]);

  return (
    <div className="relative animate-fade-up [animation-delay:320ms]">
      <div aria-hidden="true" className="absolute -inset-x-10 -top-10 -bottom-10 rounded-[3rem] bg-brand-gradient opacity-[0.12] blur-3xl" />
      <div className="relative overflow-hidden rounded-2xl border bg-card shadow-2xl shadow-violet-950/10 ring-1 ring-black/5">
        <div className="flex items-center gap-2 border-b bg-muted/40 px-4 py-2.5">
          <span className="size-2.5 rounded-full bg-[#ff5f57]" />
          <span className="size-2.5 rounded-full bg-[#febc2e]" />
          <span className="size-2.5 rounded-full bg-[#28c840]" />
          <span className="mx-auto rounded-md bg-background px-3 py-0.5 text-[11px] text-muted-foreground shadow-xs">
            forgeflow.app/projects/{current.title.toLowerCase().replace(/\s+/g, "-")}
          </span>
        </div>
        <div className="grid md:grid-cols-[300px_minmax(0,1fr)]">
          <div className="hidden flex-col gap-3 border-r bg-background/60 p-4 md:flex">
            <p className="text-[11px] font-semibold tracking-wider text-muted-foreground uppercase">Prompt</p>
            <div className="rounded-xl rounded-tr-sm bg-primary px-3.5 py-2.5 text-sm leading-6 text-primary-foreground shadow-sm">
              {current.prompt.slice(0, typed)}
              {!done ? <span className="ml-px inline-block h-4 w-px translate-y-0.5 animate-caret bg-current" /> : null}
            </div>
            <div className={cn("flex flex-col gap-2 transition-opacity duration-500", done ? "opacity-100" : "opacity-0")}>
              {["Understanding prompt", "Designing layout", "Writing React", "Preview ready"].map((label, index) => (
                <p
                  key={label}
                  className="flex items-center gap-2 text-xs text-muted-foreground"
                  style={{ animation: done ? `fade-up 0.4s ${index * 160}ms both` : undefined }}
                >
                  <span className={cn("size-1.5 rounded-full", index === 3 ? "bg-emerald-500" : "bg-primary")} />
                  {label}
                </p>
              ))}
            </div>
            <div className="mt-auto flex flex-wrap gap-1.5">
              {["Make it dark", "Add FAQ", "Serif headings"].map((chip) => (
                <span key={chip} className="rounded-full border px-2.5 py-1 text-[11px] text-muted-foreground">
                  {chip}
                </span>
              ))}
            </div>
          </div>
          <div className="bg-dot-grid p-5 sm:p-10">
            <div className="relative mx-auto max-w-2xl">
              {done ? (
                <SampleFrame key={step} sample={current} scroll className="shadow-2xl" priority={step % DEMO.length === 0} />
              ) : (
                <div className="flex aspect-[16/10] flex-col gap-3 rounded-xl border bg-card p-6 shadow-xl">
                  <div className="h-3 w-1/4 rounded-full skeleton-shimmer" />
                  <div className="h-8 w-3/4 rounded-lg skeleton-shimmer" />
                  <div className="h-8 w-1/2 rounded-lg skeleton-shimmer" />
                  <div className="mt-auto grid grid-cols-3 gap-3">
                    <div className="h-20 rounded-lg skeleton-shimmer" />
                    <div className="h-20 rounded-lg skeleton-shimmer" />
                    <div className="h-20 rounded-lg skeleton-shimmer" />
                  </div>
                </div>
              )}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

function SampleFrame({
  sample,
  className,
  priority = false,
  scroll = false,
}: {
  sample: { src: string; width: number; height: number; business?: string; title?: string };
  className?: string;
  priority?: boolean;
  scroll?: boolean;
}) {
  const name = sample.business ?? sample.title ?? "Sample";
  return (
    <div
      className={cn(
        "relative aspect-[16/10] w-full rounded-xl border bg-card shadow-sm",
        scroll ? "overflow-y-auto overscroll-contain" : "overflow-hidden",
        className,
      )}
    >
      <Image
        src={sample.src}
        width={sample.width}
        height={sample.height}
        alt={`${name}, generated with ForgeFlow`}
        sizes="(min-width: 1024px) 640px, 100vw"
        priority={priority}
        className="h-auto w-full"
      />
    </div>
  );
}

function firstSentence(text: string) {
  const end = text.indexOf(". ");
  return end === -1 ? text : text.slice(0, end + 1);
}
