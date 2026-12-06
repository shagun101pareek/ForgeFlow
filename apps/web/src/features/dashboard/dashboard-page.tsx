"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { MoreHorizontal, Search, Sparkles } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import { toast } from "sonner";

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Input } from "@/components/ui/input";
import { Skeleton } from "@/components/ui/skeleton";
import { ThemeToggle } from "@/components/theme-toggle";
import { Wordmark } from "@/components/wordmark";
import { examplePrompts } from "@/features/generation/example-prompts";
import { PromptComposer } from "@/features/generation/prompt-composer";
import {
  emptyPromptOptions,
  inferKind,
  stripDirectives,
  type PromptOptions,
} from "@/features/generation/prompt-options";
import { TemplateThumb } from "@/features/generation/template-thumb";
import { useStartDesign } from "@/features/generation/use-start-design";
import { takePendingPrompt } from "@/lib/pending-prompt";
import { useAuthStore } from "@/store/auth";
import { getErrorMessage } from "@/lib/api-error";
import { repositoryURL } from "@/features/project/publish-dialog";
import {
  deleteProject,
  duplicateProject,
  listProjects,
  type Project,
} from "@/services/projects";

import { AccountMenu } from "./account-menu";
import { CreateProjectDialog } from "./create-project-dialog";

export function DashboardPage() {
  const [query, setQuery] = useState("");
  const [prompt, setPrompt] = useState("");
  const [options, setOptions] = useState<PromptOptions>(emptyPromptOptions);
  const user = useAuthStore((state) => state.user);
  const startDesign = useStartDesign();
  const startedPending = useRef(false);
  const projects = useQuery({
    queryKey: ["projects"],
    queryFn: listProjects,
    refetchInterval: (projectsQuery) =>
      projectsQuery.state.data?.some((project) =>
        project.latestStatus === "queued" || project.latestStatus === "running",
      )
        ? 1000
        : false,
  });
  const needle = query.trim().toLowerCase();
  const visible = (projects.data ?? []).filter((project) =>
    projectMatches(project, needle),
  );
  const firstName = user?.name?.split(" ")[0];
  const { mutate: start } = startDesign;

  useEffect(() => {
    if (startedPending.current) {
      return;
    }
    startedPending.current = true;
    const pending = takePendingPrompt();
    if (pending) {
      start(pending);
    }
  }, [start]);

  return (
    <div className="flex flex-1 flex-col">
      <header className="sticky top-0 z-30 border-b bg-background/70 backdrop-blur-xl">
        <div className="mx-auto flex h-14 w-full max-w-6xl items-center justify-between gap-4 px-4 sm:px-6">
          <Wordmark href="/dashboard" />
          <div className="flex items-center gap-1.5">
            <ThemeToggle />
            <CreateProjectDialog />
            <AccountMenu />
          </div>
        </div>
      </header>
      <main className="flex flex-1 flex-col">
        <section className="relative overflow-hidden border-b">
          <div aria-hidden="true" className="pointer-events-none absolute inset-0 bg-hero-glow" />
          <div
            aria-hidden="true"
            className="pointer-events-none absolute inset-0 bg-dot-grid bg-transparent opacity-50 [mask-image:radial-gradient(ellipse_70%_80%_at_50%_0%,#000,transparent)]"
          />
          <div className="relative mx-auto flex w-full max-w-3xl flex-col items-center px-4 pt-14 pb-12 text-center sm:px-6">
            <h1 className="animate-fade-up text-4xl font-semibold tracking-[-0.04em] text-balance sm:text-5xl">
              What should we{" "}
              <span className="font-serif-accent text-brand-gradient pr-1">design</span>
              {firstName ? `, ${firstName}` : ""}?
            </h1>
            <p className="mt-3 animate-fade-up text-muted-foreground [animation-delay:80ms]">
              Describe a page. A new project opens and starts building right away.
            </p>
            <div className="mt-8 w-full animate-fade-up [animation-delay:160ms]">
              <PromptComposer
                value={prompt}
                onChange={setPrompt}
                options={options}
                onOptionsChange={setOptions}
                onSubmit={(finalPrompt) => start(finalPrompt)}
                busy={startDesign.isPending}
                busyLabel="Creating project"
                autoFocus
              />
            </div>
            <ul className="mt-6 grid w-full grid-cols-2 gap-3 sm:grid-cols-4">
              {examplePrompts.map((example, index) => (
                <li key={example.id} className="animate-fade-up" style={{ animationDelay: `${220 + index * 60}ms` }}>
                  <button
                    type="button"
                    onClick={() => setPrompt(example.text)}
                    className={`group w-full rounded-xl border bg-card/80 p-2 text-left shadow-xs backdrop-blur transition-all hover:-translate-y-0.5 hover:border-primary/40 hover:shadow-lg hover:shadow-violet-500/10 ${
                      prompt === example.text ? "border-primary ring-2 ring-primary/20" : ""
                    }`}
                  >
                    <TemplateThumb kind={example.id} className="rounded-lg shadow-none" />
                    <span className="mt-2 block px-1 text-xs font-semibold">{example.label}</span>
                  </button>
                </li>
              ))}
            </ul>
          </div>
        </section>

        <div className="mx-auto flex w-full max-w-6xl flex-1 flex-col gap-6 px-4 py-10 sm:px-6">
          <div className="flex flex-wrap items-end justify-between gap-4">
            <div>
              <h2 className="text-2xl font-semibold tracking-[-0.03em]">Your projects</h2>
              <p className="mt-1 text-sm text-muted-foreground">
                {projects.data?.length
                  ? `${projects.data.length} project${projects.data.length === 1 ? "" : "s"}`
                  : "Open a project to keep refining it."}
              </p>
            </div>
            {projects.data && projects.data.length > 0 ? (
              <div className="relative w-full max-w-xs">
                <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" />
                <Input
                  aria-label="Find a project"
                  placeholder="Find by name or prompt"
                  value={query}
                  onChange={(event) => setQuery(event.target.value)}
                  className="h-9 rounded-full pl-9"
                />
              </div>
            ) : null}
          </div>
          {projects.isPending ? (
            <ul className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3" aria-busy="true">
              {Array.from({ length: 6 }).map((_, index) => (
                <li key={index} className="rounded-2xl border p-3">
                  <div className="aspect-[16/10] rounded-xl skeleton-shimmer" />
                  <Skeleton className="mt-4 h-4 w-1/2" />
                  <Skeleton className="mt-2 h-3 w-4/5" />
                </li>
              ))}
            </ul>
          ) : null}
          {projects.isError ? (
            <div className="flex flex-wrap items-center gap-3">
              <p className="text-sm text-destructive">
                {getErrorMessage(projects.error, "Could not load projects")}
              </p>
              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={() => void projects.refetch()}
              >
                Retry
              </Button>
            </div>
          ) : null}
          {projects.data && projects.data.length === 0 ? (
            <div className="flex flex-col items-center rounded-2xl border border-dashed px-6 py-16 text-center">
              <span className="grid size-12 place-items-center rounded-2xl bg-accent text-accent-foreground">
                <Sparkles className="size-5" />
              </span>
              <p className="mt-4 text-lg font-semibold">No projects yet</p>
              <p className="mt-1 max-w-sm text-sm leading-6 text-muted-foreground">
                Describe something above, or pick a template, and your first
                project will appear here.
              </p>
            </div>
          ) : null}
          {projects.data && projects.data.length > 0 && visible.length === 0 ? (
            <p className="text-sm text-muted-foreground">No projects match that search.</p>
          ) : null}
          {visible.length > 0 ? (
            <ul className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
              {visible.map((project, index) => (
                <li key={project.id} className="animate-fade-up" style={{ animationDelay: `${Math.min(index, 8) * 40}ms` }}>
                  <ProjectCard project={project} />
                </li>
              ))}
            </ul>
          ) : null}
        </div>
      </main>
    </div>
  );
}

function projectMatches(project: Project, needle: string) {
  if (!needle) {
    return true;
  }
  return (
    project.name.toLowerCase().includes(needle) ||
    (project.latestPrompt ?? "").toLowerCase().includes(needle)
  );
}

function RepositoryLink({ url }: { url: string | undefined }) {
  const href = url ? repositoryURL(url) : null;
  if (!href) {
    return null;
  }
  return (
    <a
      href={href}
      target="_blank"
      rel="noreferrer"
      className="mt-2 block truncate text-xs underline"
    >
      {href.replace("https://github.com/", "")}
    </a>
  );
}

function StatusPill({ status }: { status: string | undefined }) {
  if (!status) {
    return null;
  }
  const running = status === "queued" || status === "running";
  const label = running ? "Building" : status === "failed" ? "Failed" : "Ready";
  return (
    <span className="inline-flex items-center gap-1.5 rounded-full bg-background/85 px-2 py-0.5 text-[11px] font-medium shadow-sm backdrop-blur">
      <span
        className={`size-1.5 rounded-full ${
          running ? "animate-pulse bg-amber-500" : status === "failed" ? "bg-destructive" : "bg-emerald-500"
        }`}
      />
      {label}
    </span>
  );
}

function relativeTime(value: string) {
  const seconds = Math.round((Date.now() - new Date(value).getTime()) / 1000);
  if (seconds < 60) {
    return "just now";
  }
  const ranges: Array<[Intl.RelativeTimeFormatUnit, number]> = [
    ["year", 60 * 60 * 24 * 365],
    ["month", 60 * 60 * 24 * 30],
    ["day", 60 * 60 * 24],
    ["hour", 60 * 60],
    ["minute", 60],
  ];
  const format = new Intl.RelativeTimeFormat("en", { numeric: "auto" });
  for (const [unit, size] of ranges) {
    if (seconds >= size) {
      return format.format(-Math.round(seconds / size), unit);
    }
  }
  return "just now";
}

function ProjectCard({ project }: { project: Project }) {
  const router = useRouter();
  const queryClient = useQueryClient();
  const [open, setOpen] = useState(false);
  const updated = project.updatedAt ? relativeTime(project.updatedAt) : null;

  const duplicate = useMutation({
    mutationFn: () => duplicateProject(project.id),
    onSuccess: async (copied) => {
      await queryClient.invalidateQueries({ queryKey: ["projects"] });
      toast.success("Project duplicated");
      router.push(`/projects/${copied.id}`);
    },
    onError: (error) => {
      toast.error(getErrorMessage(error, "Could not duplicate project"));
    },
  });

  const mutation = useMutation({
    mutationFn: () => deleteProject(project.id),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ["projects"] });
      toast.success("Project deleted");
      setOpen(false);
    },
    onError: (error) => {
      toast.error(getErrorMessage(error, "Could not delete project"));
    },
  });

  return (
    <div className="group relative flex h-full flex-col rounded-2xl border bg-card p-2.5 shadow-xs transition-all duration-300 hover:-translate-y-1 hover:border-primary/25 hover:shadow-xl hover:shadow-violet-500/10">
      <Link href={`/projects/${project.id}`} className="block rounded-xl outline-none focus-visible:ring-3 focus-visible:ring-ring/50">
        <div className="relative overflow-hidden rounded-xl">
          {project.latestPrompt ? (
            <TemplateThumb
              kind={inferKind(project.latestPrompt)}
              className="rounded-xl shadow-none transition-transform duration-500 group-hover:scale-[1.03]"
            />
          ) : (
            <div className="grid aspect-[16/10] place-items-center rounded-xl border border-dashed bg-muted/40 text-sm text-muted-foreground">
              Nothing generated yet
            </div>
          )}
          <div className="absolute top-2 left-2">
            <StatusPill status={project.latestStatus} />
          </div>
        </div>
        <div className="px-1.5 pt-3 pb-1">
          <p className="truncate font-semibold tracking-tight">{project.name}</p>
          <p className="mt-1 line-clamp-2 text-sm text-muted-foreground">
            {project.description || stripDirectives(project.latestPrompt ?? "") || "Open it and describe the first page."}
          </p>
          {updated ? (
            <p className="mt-2 text-xs text-muted-foreground/80">Updated {updated}</p>
          ) : null}
        </div>
      </Link>
      <div className="px-1.5">
        <RepositoryLink url={project.latestRepository} />
      </div>
      <div className="absolute top-4 right-4 opacity-0 transition-opacity group-focus-within:opacity-100 group-hover:opacity-100 [@media(hover:none)]:opacity-100">
          <DropdownMenu>
            <DropdownMenuTrigger
              render={
                <Button
                  variant="secondary"
                  size="icon-sm"
                  className="rounded-full shadow-sm"
                  aria-label={`Actions for ${project.name}`}
                />
              }
            >
              <MoreHorizontal />
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              <DropdownMenuItem
                disabled={duplicate.isPending || mutation.isPending}
                onClick={() => duplicate.mutate()}
              >
                {duplicate.isPending ? "Copying…" : "Duplicate"}
              </DropdownMenuItem>
              <DropdownMenuItem
                variant="destructive"
                disabled={duplicate.isPending || mutation.isPending}
                onClick={() => setOpen(true)}
              >
                Delete
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
      </div>
          <AlertDialog open={open} onOpenChange={setOpen}>
            <AlertDialogContent>
              <AlertDialogHeader>
                <AlertDialogTitle>Delete {project.name}?</AlertDialogTitle>
                <AlertDialogDescription>
                  This removes the project from your account.
                </AlertDialogDescription>
              </AlertDialogHeader>
              <AlertDialogFooter>
                <AlertDialogCancel>Cancel</AlertDialogCancel>
                <AlertDialogAction
                  variant="destructive"
                  disabled={mutation.isPending}
                  onClick={() => mutation.mutate()}
                >
                  {mutation.isPending ? "Deleting…" : "Delete"}
                </AlertDialogAction>
              </AlertDialogFooter>
            </AlertDialogContent>
          </AlertDialog>
    </div>
  );
}
