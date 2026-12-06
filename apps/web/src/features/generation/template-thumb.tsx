import { cn } from "@/lib/utils";

import type { PageKind } from "./prompt-options";

/**
 * A small drawn preview of each layout, built from divs so it scales with its
 * container and follows the theme. Used for templates and project cards.
 */
export function TemplateThumb({
  kind,
  className,
  animated = false,
}: {
  kind: PageKind;
  className?: string;
  animated?: boolean;
}) {
  return (
    <div
      aria-hidden="true"
      className={cn(
        "relative flex aspect-[16/10] w-full flex-col overflow-hidden rounded-xl border bg-card text-[0px] shadow-sm",
        className,
      )}
    >
      <div className="flex items-center gap-1 border-b bg-muted/60 px-2 py-1.5">
        <span className="size-1.5 rounded-full bg-foreground/15" />
        <span className="size-1.5 rounded-full bg-foreground/15" />
        <span className="size-1.5 rounded-full bg-foreground/15" />
        <span className="ml-2 h-1.5 w-1/4 rounded-full bg-foreground/10" />
      </div>
      <div className={cn("flex-1", animated && "[&>*>*]:animate-fade-up")}>
        {kind === "landing" ? <Landing /> : null}
        {kind === "dashboard" ? <Dashboard /> : null}
        {kind === "portfolio" ? <Portfolio /> : null}
        {kind === "pricing" ? <Pricing /> : null}
      </div>
    </div>
  );
}

function Landing() {
  return (
    <div className="grid h-full grid-cols-[1.1fr_0.9fr] gap-[6%] bg-[radial-gradient(ellipse_at_10%_0%,color-mix(in_oklch,var(--brand-1)_18%,transparent),transparent_60%)] p-[7%]">
      <div className="flex flex-col justify-center gap-[8%]">
        <span className="h-[7%] w-1/3 rounded-full bg-violet-500/25" />
        <span className="h-[12%] w-full rounded bg-foreground/80" />
        <span className="h-[12%] w-4/5 rounded bg-foreground/80" />
        <span className="h-[6%] w-11/12 rounded-full bg-foreground/15" />
        <div className="flex gap-[6%] pt-[4%]">
          <span className="h-[1.1em] min-h-3 w-2/5 rounded-full bg-violet-600" />
          <span className="h-[1.1em] min-h-3 w-1/3 rounded-full border border-foreground/20" />
        </div>
      </div>
      <div className="flex flex-col gap-[6%] rounded-lg border bg-background/80 p-[8%] shadow-sm">
        <div className="flex h-1/2 items-end gap-[6%] rounded bg-violet-500/10 p-[6%]">
          {[40, 65, 50, 85, 70].map((height, index) => (
            <span
              key={index}
              style={{ height: `${height}%` }}
              className="flex-1 rounded-sm bg-gradient-to-t from-violet-600 to-fuchsia-500"
            />
          ))}
        </div>
        <span className="h-[12%] rounded bg-foreground/10" />
        <span className="h-[12%] rounded bg-foreground/10" />
      </div>
    </div>
  );
}

function Dashboard() {
  return (
    <div className="flex h-full flex-col">
      <div className="h-[12%] bg-zinc-900 dark:bg-black" />
      <div className="flex flex-1 flex-col gap-[5%] bg-muted/50 p-[6%]">
        <span className="h-[8%] w-1/3 rounded bg-foreground/70" />
        <div className="grid h-[34%] grid-cols-3 gap-[4%]">
          {["bg-indigo-500", "bg-sky-500", "bg-violet-500"].map((tone) => (
            <div key={tone} className="flex flex-col justify-between rounded-md border-t-2 border-t-indigo-500 bg-card p-[10%] shadow-sm">
              <span className="h-[30%] w-1/2 rounded bg-foreground/70" />
              <div className="flex h-[30%] items-end gap-[6%]">
                {[3, 5, 4, 7].map((height, index) => (
                  <span key={index} style={{ height: `${height * 13}%` }} className={cn("flex-1 rounded-sm opacity-60", tone)} />
                ))}
              </div>
            </div>
          ))}
        </div>
        <div className="flex flex-1 flex-col overflow-hidden rounded-md bg-card shadow-sm">
          {[0, 1, 2].map((row) => (
            <div key={row} className="flex flex-1 items-center gap-[4%] border-b px-[4%] last:border-0">
              <span className="size-[0.9em] min-h-2 min-w-2 rounded-full bg-indigo-500/60" />
              <span className="h-[22%] w-1/3 rounded bg-foreground/40" />
              <span className="ml-auto h-[22%] w-1/5 rounded bg-foreground/15" />
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}

function Portfolio() {
  return (
    <div className="flex h-full flex-col gap-[5%] bg-[#f6f1e9] p-[8%] dark:bg-[#1d1813]">
      <span className="h-[5%] w-1/5 rounded-full bg-orange-700/50" />
      <span className="h-[16%] w-3/4 rounded-sm bg-[#1d1813] dark:bg-[#f6f1e9]" />
      <span className="h-[16%] w-1/2 rounded-sm bg-[#1d1813] dark:bg-[#f6f1e9]" />
      <div className="mt-auto flex flex-col">
        {[0, 1, 2].map((row) => (
          <div key={row} className="flex items-center gap-[6%] border-t border-[#1d1813]/20 py-[3%] dark:border-[#f6f1e9]/20">
            <span className="h-[0.5em] min-h-1.5 w-[6%] rounded-sm bg-orange-700/60" />
            <span className="h-[0.6em] min-h-2 w-1/3 rounded-sm bg-[#1d1813]/70 dark:bg-[#f6f1e9]/70" />
            <span className="h-[0.4em] min-h-1 w-1/3 rounded-full bg-[#1d1813]/20 dark:bg-[#f6f1e9]/20" />
          </div>
        ))}
      </div>
    </div>
  );
}

function Pricing() {
  return (
    <div className="flex h-full flex-col items-center gap-[5%] bg-[radial-gradient(ellipse_at_50%_0%,rgba(4,120,87,0.16),transparent_65%)] p-[6%]">
      <span className="h-[8%] w-2/5 rounded bg-foreground/75" />
      <span className="h-[4%] w-1/4 rounded-full bg-emerald-600/30" />
      <div className="grid w-full flex-1 grid-cols-3 items-end gap-[4%] pt-[3%]">
        {[0, 1, 2].map((plan) => (
          <div
            key={plan}
            className={cn(
              "flex flex-col gap-[8%] rounded-md border bg-card p-[10%] shadow-sm",
              plan === 1 ? "h-full border-emerald-600 ring-1 ring-emerald-600/40" : "h-[88%]",
            )}
          >
            <span className="h-[8%] w-1/2 rounded bg-foreground/50" />
            <span className="h-[14%] w-2/3 rounded bg-foreground/80" />
            {[0, 1, 2].map((line) => (
              <span key={line} className="h-[5%] w-full rounded-full bg-foreground/12" />
            ))}
            <span className={cn("mt-auto h-[12%] rounded-full", plan === 1 ? "bg-emerald-600" : "border border-foreground/20")} />
          </div>
        ))}
      </div>
    </div>
  );
}
