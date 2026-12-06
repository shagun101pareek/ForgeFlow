import Link from "next/link";

import { cn } from "@/lib/utils";

export function Wordmark({
  href = "/",
  compact = false,
  className,
}: {
  href?: string;
  compact?: boolean;
  className?: string;
}) {
  return (
    <Link
      href={href}
      className={cn(
        "group inline-flex items-center gap-2 text-[15px] font-semibold tracking-tight text-foreground",
        className,
      )}
    >
      <span
        aria-hidden="true"
        className="relative grid size-7 place-items-center overflow-hidden rounded-lg bg-brand-gradient shadow-md shadow-violet-500/25 transition-transform group-hover:scale-105 group-hover:-rotate-3"
      >
        <svg viewBox="0 0 24 24" className="size-4 text-white" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round">
          <path d="M5 7h10M5 12h14M5 17h7" />
        </svg>
      </span>
      {compact ? <span className="sr-only">ForgeFlow</span> : "ForgeFlow"}
    </Link>
  );
}
