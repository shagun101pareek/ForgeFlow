"use client";

import { Sparkles } from "lucide-react";
import Image from "next/image";
import { useSyncExternalStore, type ReactNode } from "react";

import { ThemeToggle } from "@/components/theme-toggle";
import { Wordmark } from "@/components/wordmark";
import { peekPendingPrompt } from "@/lib/pending-prompt";

// sessionStorage does not notify this tab of its own writes; read it once.
const subscribeToNothing = () => () => {};

export function AuthFrame({
  title,
  description,
  children,
  footer,
}: {
  title: string;
  description: string;
  children: ReactNode;
  footer: ReactNode;
}) {
  const pending = useSyncExternalStore(
    subscribeToNothing,
    peekPendingPrompt,
    () => null,
  );

  return (
    <main className="grid flex-1 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.05fr)]">
      <div className="flex flex-col px-6 py-6 sm:px-10">
        <div className="flex items-center justify-between">
          <Wordmark />
          <ThemeToggle />
        </div>
        <div className="flex flex-1 items-center justify-center py-12">
          <div className="w-full max-w-sm animate-fade-up">
            <h1 className="text-3xl font-semibold tracking-[-0.035em]">{title}</h1>
            <p className="mt-2 text-sm text-muted-foreground">{description}</p>
            {pending ? (
              <div className="mt-6 flex gap-3 rounded-xl border border-primary/20 bg-accent/60 p-3 text-sm">
                <Sparkles className="mt-0.5 size-4 shrink-0 text-primary" />
                <div className="min-w-0">
                  <p className="font-medium text-accent-foreground">Your prompt is saved</p>
                  <p className="mt-0.5 line-clamp-2 text-muted-foreground">{pending}</p>
                </div>
              </div>
            ) : null}
            <div className="mt-8">{children}</div>
            <div className="mt-6 text-sm text-muted-foreground">{footer}</div>
          </div>
        </div>
      </div>
      <aside className="relative hidden overflow-hidden border-l bg-zinc-950 lg:block">
        <div aria-hidden="true" className="absolute inset-0 bg-[radial-gradient(ellipse_70%_60%_at_70%_20%,rgba(168,85,247,0.45),transparent_70%),radial-gradient(ellipse_50%_50%_at_10%_90%,rgba(236,72,153,0.3),transparent_70%)]" />
        <div aria-hidden="true" className="absolute inset-0 bg-[radial-gradient(circle_at_1px_1px,rgba(255,255,255,0.1)_1px,transparent_0)] [background-size:22px_22px]" />
        <div className="relative flex h-full flex-col justify-between p-12 text-white">
          <div className="relative mx-auto mt-6 h-[360px] w-full max-w-md">
            <div className="absolute top-0 left-0 w-[72%] -rotate-6 animate-float">
              <SampleShot src="/samples/landing.webp" alt="Ember & Oak, a landing page made with ForgeFlow" />
            </div>
            <div className="absolute top-24 right-0 w-[64%] rotate-3 animate-float [animation-delay:-2s]">
              <SampleShot src="/samples/pricing.webp" alt="Loop, a pricing page made with ForgeFlow" />
            </div>
            <div className="absolute bottom-0 left-[12%] w-[58%] -rotate-2 animate-float [animation-delay:-4s]">
              <SampleShot src="/samples/dashboard.webp" alt="Brightsmile, a dashboard made with ForgeFlow" />
            </div>
          </div>
          <div>
            <p className="text-3xl leading-tight font-semibold tracking-[-0.03em] text-balance">
              From a sentence to a{" "}
              <span className="font-serif-accent bg-gradient-to-r from-violet-300 via-fuchsia-300 to-amber-200 bg-clip-text text-transparent">
                prototype you can click.
              </span>
            </p>
            <p className="mt-3 max-w-md text-sm text-zinc-400">
              Generate multi-page React interfaces, refine them in plain words, and publish the code.
            </p>
          </div>
        </div>
      </aside>
    </main>
  );
}

function SampleShot({ src, alt }: { src: string; alt: string }) {
  return (
    <div className="aspect-[16/10] overflow-hidden rounded-xl border border-white/10 bg-card shadow-2xl">
      <Image src={src} alt={alt} width={1280} height={2000} sizes="360px" className="h-auto w-full" />
    </div>
  );
}
