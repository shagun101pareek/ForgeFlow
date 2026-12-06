"use client";

import {
  ArrowUp,
  Check,
  LayoutList,
  Loader2,
  Palette,
  Undo2,
  WandSparkles,
  X,
} from "lucide-react";
import { useEffect, useLayoutEffect, useRef, useState, type ReactNode } from "react";

import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import { cn } from "@/lib/utils";

import {
  ACCENTS,
  SECTION_OPTIONS,
  composePrompt,
  enhancePrompt,
  optionLabels,
  removeOption,
  type PromptOptions,
} from "./prompt-options";

const MAX_PROMPT = 8000;

const DEFAULT_IDEAS = [
  "A landing page for a coffee subscription that ships beans every two weeks…",
  "A dashboard for a dental clinic: today's patients, open slots, and unpaid invoices…",
  "A portfolio for a ceramic artist with a shop page and commission form…",
  "A pricing page for a podcast editing tool with three plans…",
  "A waitlist page for a running app that plans your week around races…",
];

export function PromptComposer({
  value,
  onChange,
  options,
  onOptionsChange,
  onSubmit,
  busy = false,
  busyLabel = "Generating",
  variant = "hero",
  ideas = DEFAULT_IDEAS,
  submitLabel = "Generate",
  autoFocus = false,
  footer,
}: {
  value: string;
  onChange: (value: string) => void;
  options: PromptOptions;
  onOptionsChange: (options: PromptOptions) => void;
  /** Receives the final prompt: the text plus the chosen options. */
  onSubmit: (prompt: string) => void;
  busy?: boolean;
  busyLabel?: string;
  variant?: "hero" | "panel";
  ideas?: string[];
  submitLabel?: string;
  autoFocus?: boolean;
  footer?: ReactNode;
}) {
  const textareaRef = useRef<HTMLTextAreaElement>(null);
  const [focused, setFocused] = useState(false);
  const [beforeEnhance, setBeforeEnhance] = useState<string | null>(null);
  const [flash, setFlash] = useState(false);
  const idea = useTypewriter(ideas, !value && !focused);
  const hero = variant === "hero";
  const trimmed = value.trim();
  const chips = optionLabels(options);

  useLayoutEffect(() => {
    const node = textareaRef.current;
    if (!node) {
      return;
    }
    node.style.height = "auto";
    node.style.height = `${Math.min(node.scrollHeight, hero ? 280 : 168)}px`;
  }, [value, hero]);

  useEffect(() => {
    if (autoFocus) {
      textareaRef.current?.focus();
    }
  }, [autoFocus]);

  function submit() {
    if (!trimmed || busy) {
      return;
    }
    onSubmit(composePrompt(value, options));
  }

  function enhance() {
    if (!trimmed) {
      return;
    }
    setBeforeEnhance(value);
    onChange(enhancePrompt(value));
    setFlash(true);
    window.setTimeout(() => setFlash(false), 700);
  }

  return (
    <div
      className={cn(
        "group/composer relative rounded-2xl border bg-card text-left shadow-sm transition-shadow",
        hero && "rounded-3xl shadow-xl shadow-violet-500/5",
        focused && "glow-ring shadow-lg shadow-violet-500/10",
      )}
    >
      <div className="relative">
        <textarea
          ref={textareaRef}
          aria-label="Describe the interface"
          value={value}
          rows={3}
          maxLength={MAX_PROMPT}
          onFocus={() => setFocused(true)}
          onBlur={() => setFocused(false)}
          onChange={(event) => {
            setBeforeEnhance(null);
            onChange(event.target.value);
          }}
          onKeyDown={(event) => {
            if (event.key === "Enter" && !event.shiftKey && !event.nativeEvent.isComposing) {
              event.preventDefault();
              event.stopPropagation();
              submit();
            }
          }}
          className={cn(
            "block w-full resize-none bg-transparent outline-none placeholder:text-transparent",
            hero ? "min-h-28 px-5 pt-5 pb-2 text-base leading-7 sm:text-lg" : "min-h-20 px-4 pt-3.5 pb-1 text-sm leading-6",
            flash && "animate-[fade-up_0.5s_ease_both]",
          )}
          placeholder="Describe the interface you want"
        />
        {!value ? (
          <p
            aria-hidden="true"
            className={cn(
              "pointer-events-none absolute inset-x-0 top-0 text-muted-foreground/80",
              hero ? "px-5 pt-5 text-base leading-7 sm:text-lg" : "px-4 pt-3.5 text-sm leading-6",
            )}
          >
            {focused ? "Describe the interface you want…" : idea}
            {!focused ? <span className="ml-px inline-block h-[1.1em] w-px translate-y-[0.2em] animate-caret bg-foreground/60" /> : null}
          </p>
        ) : null}
      </div>

      {chips.length ? (
        <div className={cn("flex flex-wrap gap-1.5", hero ? "px-5 pb-1" : "px-4 pb-1")}>
          {chips.map((chip) => (
            <button
              key={chip.key}
              type="button"
              onClick={() => onOptionsChange(removeOption(options, chip.key))}
              className="group/chip inline-flex items-center gap-1 rounded-full bg-accent px-2.5 py-0.5 text-xs font-medium text-accent-foreground transition-colors hover:bg-accent/70"
            >
              {chip.label}
              <X className="size-3 opacity-60 group-hover/chip:opacity-100" />
              <span className="sr-only">Remove</span>
            </button>
          ))}
        </div>
      ) : null}

      <div className={cn("flex items-center gap-1", hero ? "px-3 pt-1 pb-3" : "px-2 pt-1 pb-2")}>
        {beforeEnhance !== null ? (
          <ToolbarButton
            onClick={() => {
              onChange(beforeEnhance);
              setBeforeEnhance(null);
            }}
            label="Undo"
          >
            <Undo2 />
          </ToolbarButton>
        ) : (
          <ToolbarButton
            onClick={enhance}
            disabled={!trimmed || busy}
            label="Enhance"
            title="Expand your idea into a structured brief"
          >
            <WandSparkles />
          </ToolbarButton>
        )}
        <StylePopover options={options} onChange={onOptionsChange} compact={!hero} />
        <SectionsPopover options={options} onChange={onOptionsChange} compact={!hero} />

        <div className="ml-auto flex min-w-0 items-center gap-2">
          {value.length > MAX_PROMPT * 0.8 ? (
            <span className="text-xs tabular-nums text-muted-foreground">
              {value.length.toLocaleString()}/{MAX_PROMPT.toLocaleString()}
            </span>
          ) : (
            <span className={cn("hidden text-xs text-muted-foreground", hero && "sm:inline")}>
              <kbd className="font-sans">↵</kbd> to {submitLabel.toLowerCase()} ·{" "}
              <kbd className="font-sans">⇧↵</kbd> new line
            </span>
          )}
          <button
            type="button"
            onClick={submit}
            disabled={!trimmed || busy}
            aria-label={busy ? busyLabel : submitLabel}
            className={cn(
              "inline-flex items-center justify-center gap-1.5 rounded-full font-medium text-white shadow-md shadow-violet-500/25 transition-all",
              "bg-brand-gradient bg-[length:200%_100%] hover:bg-right hover:shadow-lg hover:shadow-fuchsia-500/30 active:scale-95",
              "disabled:cursor-not-allowed disabled:opacity-40 disabled:shadow-none",
              hero ? "h-10 px-4 text-sm" : "h-8 px-3 text-xs",
            )}
          >
            {busy ? (
              <>
                <Loader2 className="size-4 animate-spin" />
                <span className="hidden sm:inline">{busyLabel}</span>
              </>
            ) : (
              <>
                <span className={cn(!hero && "hidden sm:inline")}>{submitLabel}</span>
                <ArrowUp className="size-4" />
              </>
            )}
          </button>
        </div>
      </div>
      {footer}
    </div>
  );
}

function ToolbarButton({
  children,
  label,
  compact = false,
  className,
  ...props
}: React.ComponentProps<"button"> & { label: string; compact?: boolean }) {
  return (
    <button
      type="button"
      className={cn(
        "inline-flex h-8 shrink-0 items-center gap-1.5 rounded-full px-2.5 text-xs font-medium text-muted-foreground transition-colors",
        "hover:bg-muted hover:text-foreground disabled:pointer-events-none disabled:opacity-40 aria-expanded:bg-muted aria-expanded:text-foreground",
        "[&_svg]:size-3.5",
        className,
      )}
      {...props}
    >
      {children}
      <span className={cn(compact ? "sr-only" : "max-sm:sr-only")}>{label}</span>
    </button>
  );
}

function StylePopover({
  options,
  onChange,
  compact = false,
}: {
  options: PromptOptions;
  onChange: (options: PromptOptions) => void;
  compact?: boolean;
}) {
  function toggle<K extends "scheme" | "type" | "density" | "accent">(
    key: K,
    value: PromptOptions[K],
  ) {
    onChange({ ...options, [key]: options[key] === value ? undefined : value });
  }

  return (
    <Popover>
      <PopoverTrigger render={<ToolbarButton label="Style" compact={compact} title="Style" />}>
        <Palette />
      </PopoverTrigger>
      <PopoverContent align="start" className="w-72 gap-4 p-4">
        <OptionGroup label="Theme">
          <Segmented
            value={options.scheme}
            items={[
              { id: "light", label: "Light" },
              { id: "dark", label: "Dark" },
            ]}
            onSelect={(id) => toggle("scheme", id as PromptOptions["scheme"])}
          />
        </OptionGroup>
        <OptionGroup label="Accent">
          <div className="flex flex-wrap gap-2">
            {ACCENTS.map((accent) => {
              const selected = options.accent === accent.id;
              return (
                <button
                  key={accent.id}
                  type="button"
                  title={accent.label}
                  aria-label={`${accent.label} accent`}
                  aria-pressed={selected}
                  onClick={() => toggle("accent", accent.id)}
                  style={{ background: accent.swatch }}
                  className={cn(
                    "grid size-7 place-items-center rounded-full text-white ring-offset-2 ring-offset-popover transition-transform hover:scale-110",
                    selected && "ring-2 ring-foreground",
                  )}
                >
                  {selected ? <Check className="size-3.5" /> : null}
                </button>
              );
            })}
          </div>
        </OptionGroup>
        <OptionGroup label="Headings">
          <Segmented
            value={options.type}
            items={[
              { id: "sans", label: "Sans" },
              { id: "serif", label: "Serif", className: "font-serif-accent text-sm not-italic" },
            ]}
            onSelect={(id) => toggle("type", id as PromptOptions["type"])}
          />
        </OptionGroup>
        <OptionGroup label="Spacing">
          <Segmented
            value={options.density}
            items={[
              { id: "airy", label: "Airy" },
              { id: "compact", label: "Compact" },
            ]}
            onSelect={(id) => toggle("density", id as PromptOptions["density"])}
          />
        </OptionGroup>
        <p className="text-xs text-muted-foreground">
          Leave any of these unset and the generator picks what fits the prompt.
        </p>
      </PopoverContent>
    </Popover>
  );
}

function SectionsPopover({
  options,
  onChange,
  compact = false,
}: {
  options: PromptOptions;
  onChange: (options: PromptOptions) => void;
  compact?: boolean;
}) {
  return (
    <Popover>
      <PopoverTrigger render={<ToolbarButton label="Sections" compact={compact} title="Sections" />}>
        <LayoutList />
      </PopoverTrigger>
      <PopoverContent align="start" className="w-60 gap-1 p-1.5">
        <p className="px-2 pt-1.5 pb-1 text-xs font-medium text-muted-foreground">
          Make sure the page includes
        </p>
        {SECTION_OPTIONS.map((section) => {
          const checked = options.sections.includes(section.id);
          return (
            <button
              key={section.id}
              type="button"
              role="menuitemcheckbox"
              aria-checked={checked}
              onClick={() =>
                onChange({
                  ...options,
                  sections: checked
                    ? options.sections.filter((item) => item !== section.id)
                    : [...options.sections, section.id],
                })
              }
              className="flex items-center gap-2.5 rounded-md px-2 py-1.5 text-left text-sm hover:bg-muted"
            >
              <span
                className={cn(
                  "grid size-4 place-items-center rounded border transition-colors",
                  checked && "border-primary bg-primary text-primary-foreground",
                )}
              >
                {checked ? <Check className="size-3" /> : null}
              </span>
              {section.label}
            </button>
          );
        })}
      </PopoverContent>
    </Popover>
  );
}

function OptionGroup({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="flex flex-col gap-2">
      <p className="text-xs font-medium text-muted-foreground">{label}</p>
      {children}
    </div>
  );
}

function Segmented({
  value,
  items,
  onSelect,
}: {
  value: string | undefined;
  items: { id: string; label: string; className?: string }[];
  onSelect: (id: string) => void;
}) {
  return (
    <div className="grid grid-flow-col gap-1 rounded-lg bg-muted p-1">
      {items.map((item) => (
        <button
          key={item.id}
          type="button"
          aria-pressed={value === item.id}
          onClick={() => onSelect(item.id)}
          className={cn(
            "rounded-md px-3 py-1.5 text-xs font-medium text-muted-foreground transition-all",
            value === item.id && "bg-background text-foreground shadow-sm",
            item.className,
          )}
        >
          {item.label}
        </button>
      ))}
    </div>
  );
}

/** Types each phrase out, holds, then erases it, while `active`. */
function useTypewriter(phrases: string[], active: boolean) {
  const [state, setState] = useState({ index: 0, length: 0, deleting: false });

  useEffect(() => {
    if (!active || phrases.length === 0) {
      return;
    }
    const phrase = phrases[state.index % phrases.length];
    let delay = state.deleting ? 18 : 38;
    if (!state.deleting && state.length === phrase.length) {
      delay = 2200;
    }
    const id = window.setTimeout(() => {
      setState((current) => {
        const text = phrases[current.index % phrases.length];
        if (!current.deleting && current.length < text.length) {
          return { ...current, length: current.length + 1 };
        }
        if (!current.deleting) {
          return { ...current, deleting: true };
        }
        if (current.length > 0) {
          return { ...current, length: current.length - 1 };
        }
        return { index: current.index + 1, length: 0, deleting: false };
      });
    }, delay);
    return () => window.clearTimeout(id);
  }, [active, phrases, state]);

  return phrases.length ? phrases[state.index % phrases.length].slice(0, state.length) : "";
}
