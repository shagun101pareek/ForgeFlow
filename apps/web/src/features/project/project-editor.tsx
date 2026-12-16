"use client";

import {
  useMutation,
  useQuery,
  useQueryClient,
  type UseQueryResult,
} from "@tanstack/react-query";
import axios from "axios";
import {
  AlertCircle,
  ArrowLeft,
  Check,
  Code2,
  Download,
  ExternalLink,
  Eye,
  Loader2,
  Monitor,
  MoreHorizontal,
  PanelRight,
  PencilLine,
  RotateCcw,
  Save,
  Smartphone,
  Sparkles,
  Tablet,
  Trash2,
  UploadCloud,
  WandSparkles,
} from "lucide-react";
import dynamic from "next/dynamic";
import Link from "next/link";
import { useEffect, useRef, useState, type ReactNode } from "react";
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
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet";
import { Skeleton } from "@/components/ui/skeleton";
import { ThemeToggle } from "@/components/theme-toggle";
import { Wordmark } from "@/components/wordmark";
import { AccountMenu } from "@/features/dashboard/account-menu";
import { examplePrompts } from "@/features/generation/example-prompts";
import {
  GENERATION_PHASES,
  generationPhase,
} from "@/features/generation/generation-phases";
import { PromptComposer } from "@/features/generation/prompt-composer";
import {
  REFINEMENTS,
  composePrompt,
  optionLabels,
  parsePromptOptions,
  stripDirectives,
} from "@/features/generation/prompt-options";
import { TemplateThumb } from "@/features/generation/template-thumb";
import { SourceView } from "@/features/preview/source-view";
import { ProjectImage } from "@/features/project/project-image";
import { PublishDialog, repositoryURL } from "@/features/project/publish-dialog";
import { getErrorMessage } from "@/lib/api-error";
import { cn } from "@/lib/utils";
import type { GenerationPromptInput } from "@/lib/validators";
import {
  deleteGeneration,
  downloadGeneration,
  enqueueGeneration,
  generationIsActive,
  getGeneration,
  getLatestGeneration,
  listGenerations,
  saveGeneration,
  waitForGeneration,
  type GenerationSummary,
} from "@/services/generation";
import { getProject, updateProject } from "@/services/projects";
import { useEditorStore, type EditorPage } from "@/store/editor";

const LivePreview = dynamic(
  () =>
    import("@/features/preview/live-preview").then((mod) => mod.LivePreview),
  { ssr: false },
);

type Device = "desktop" | "tablet" | "mobile";

const EDIT_IDEAS = [
  'Rename it to "Margin"…',
  'Change the headline to "Notes that remember"…',
  "Add an FAQ and remove the stats…",
  "Make it dark with a green accent…",
  "Use a split hero and bento features…",
];

const CREATE_IDEAS = [
  "Describe the page you want…",
  "A landing page for a coffee subscription that ships every two weeks…",
  "A dashboard for a dental clinic: today's patients and open slots…",
];

const DEVICES: { id: Device; label: string; icon: typeof Monitor }[] = [
  { id: "desktop", label: "Desktop", icon: Monitor },
  { id: "tablet", label: "Tablet", icon: Tablet },
  { id: "mobile", label: "Phone", icon: Smartphone },
];

export function ProjectEditor({ projectId }: { projectId: string }) {
  const queryClient = useQueryClient();
  const project = useQuery({
    queryKey: ["project", projectId],
    queryFn: () => getProject(projectId),
    retry: false,
  });
  const pages = useEditorStore((state) => state.pages);
  const activePageId = useEditorStore((state) => state.activePageId);
  const prompt = useEditorStore((state) => state.prompt);
  const promptOptions = useEditorStore((state) => state.promptOptions);
  const files = useEditorStore((state) => state.files);
  const specification = useEditorStore((state) => state.specification);
  const generationId = useEditorStore((state) => state.generationId);
  const githubUrl = useEditorStore((state) => state.githubUrl);
  const generationError = useEditorStore((state) => state.generationError);
  const activeFilePath = useEditorStore((state) => state.activeFilePath);
  const savedFiles = useEditorStore((state) => state.savedFiles);
  const setActiveFile = useEditorStore((state) => state.setActiveFile);
  const updateFile = useEditorStore((state) => state.updateFile);
  const setActivePage = useEditorStore((state) => state.setActivePage);
  const setPrompt = useEditorStore((state) => state.setPrompt);
  const setPromptOptions = useEditorStore((state) => state.setPromptOptions);
  const loadGeneration = useEditorStore((state) => state.loadGeneration);
  const setGithubUrl = useEditorStore((state) => state.setGithubUrl);
  const resetWorkspace = useEditorStore((state) => state.resetWorkspace);
  const activePage = pages.find((page) => page.id === activePageId) ?? pages[0];
  const [draftName, setDraftName] = useState<string | null>(null);
  const [openingVersionId, setOpeningVersionId] = useState<string | null>(null);
  const [downloading, setDownloading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [pendingLoss, setPendingLoss] = useState<
    | { kind: "generate"; prompt: string; baseGenerationId?: string }
    | { kind: "open"; id: string }
    | null
  >(null);
  const pendingLossRef = useRef(pendingLoss);
  const unsaved = JSON.stringify(files) !== savedFiles;
  const [canvas, setCanvas] = useState<"preview" | "source">("preview");
  const [device, setDevice] = useState<Device>("desktop");
  const [previewNonce, setPreviewNonce] = useState(0);
  // With a design on the canvas, a prompt edits it unless the person asks
  // for a fresh design.
  const [startFresh, setStartFresh] = useState(false);
  const [publishOpen, setPublishOpen] = useState(false);
  const [detailsOpen, setDetailsOpen] = useState(false);
  const [phaseSnapshot, setPhaseSnapshot] = useState<{
    label: (typeof GENERATION_PHASES)[number];
    index: number;
    progress: number;
  } | null>(null);
  const name = draftName ?? project.data?.name ?? "";
  const loadedProject = useRef<string | null>(null);

  const versions = useQuery({
    queryKey: ["generations", projectId],
    queryFn: () => listGenerations(projectId),
    refetchInterval: (query) =>
      query.state.data?.some((version) => generationIsActive(version.status))
        ? 500
        : false,
  });
  const latest = useQuery({
    queryKey: ["generation-latest", projectId],
    queryFn: () => getLatestGeneration(projectId),
    retry: false,
    refetchInterval: (query) =>
      generationIsActive(query.state.data?.status) ? 500 : false,
  });

  useEffect(() => {
    loadedProject.current = null;
    resetWorkspace();
  }, [projectId, resetWorkspace]);

  useEffect(() => {
    if (latest.isPending || latest.isFetching) {
      return;
    }
    if (loadedProject.current === projectId) {
      return;
    }
    if (!latest.data || generationIsActive(latest.data.status)) {
      return;
    }
    loadedProject.current = projectId;
    if (latest.data.status === "failed") {
      // A failed edit should not hide the last good design: open the newest
      // completed version, and show the failure only when there is none.
      const failed = latest.data;
      void (async () => {
        try {
          const list = await listGenerations(projectId);
          const good = list.find((version) => version.status === "completed");
          loadGeneration(good ? await getGeneration(projectId, good.id) : failed);
        } catch {
          loadGeneration(failed);
        }
      })();
      return;
    }
    loadGeneration(latest.data);
    if (latest.data.status === "completed") {
      void queryClient.invalidateQueries({ queryKey: ["projects"] });
    }
  }, [
    latest.data,
    latest.isFetching,
    latest.isPending,
    loadGeneration,
    projectId,
    queryClient,
  ]);

  const rename = useMutation({
    mutationFn: (nextName: string) =>
      updateProject(projectId, { name: nextName }),
    onSuccess: async (updated) => {
      setDraftName(null);
      queryClient.setQueryData(["project", projectId], updated);
      await queryClient.invalidateQueries({ queryKey: ["projects"] });
    },
    onError: (error) => {
      setDraftName(null);
      toast.error(getErrorMessage(error, "Could not rename project"));
    },
  });

  function saveName() {
    const nextName = name.trim();
    if (!project.data || !nextName || nextName === project.data.name) {
      setDraftName(null);
      return;
    }
    rename.mutate(nextName);
  }

  const generation = useMutation({
    mutationFn: async (input: GenerationPromptInput) => {
      const queued = await enqueueGeneration(input);
      await queryClient.invalidateQueries({ queryKey: ["generations", projectId] });
      return waitForGeneration(input.projectId, queued.id);
    },
    onSuccess: (result) => {
      loadedProject.current = projectId;
      loadGeneration(result);
      setCanvas("preview");
      setStartFresh(false);
      queryClient.setQueryData(["generation-latest", projectId], result);
      void queryClient.invalidateQueries({ queryKey: ["generations", projectId] });
      void queryClient.invalidateQueries({ queryKey: ["projects"] });
      toast.success("Preview is ready");
    },
    onError: (error) => {
      void queryClient.invalidateQueries({ queryKey: ["generations", projectId] });
      const message =
        error instanceof Error && !axios.isAxiosError(error) && error.message
          ? error.message
          : getErrorMessage(error, "Could not generate the interface");
      toast.error(message, { duration: message.length > 120 ? 12000 : 5000 });
    },
  });

  /**
   * Starts a generation from a final prompt (text plus style lines). With
   * `edit`, the prompt changes the version on the canvas instead.
   */
  function generate(finalPrompt: string, edit = false) {
    const nextPrompt = finalPrompt.trim();
    if (!nextPrompt) {
      toast.error("Enter a prompt first");
      return;
    }
    const baseGenerationId = edit && generationId ? generationId : undefined;
    if (unsaved) {
      const next = { kind: "generate" as const, prompt: nextPrompt, baseGenerationId };
      pendingLossRef.current = next;
      setPendingLoss(next);
      return;
    }
    generation.mutate({ projectId, prompt: nextPrompt, baseGenerationId });
  }

  function generateFromComposer() {
    generate(composePrompt(prompt, promptOptions));
  }

  function refine(instruction: string) {
    generate(instruction, true);
  }

  function startTemplate(text: string) {
    setPrompt(text);
    generate(composePrompt(text, promptOptions));
  }

  function requestOpenVersion(id: string) {
    if (id === generationId || openingVersionId) {
      return;
    }
    if (unsaved) {
      const next = { kind: "open" as const, id };
      pendingLossRef.current = next;
      setPendingLoss(next);
      return;
    }
    void openVersion(id);
  }

  function confirmLoss() {
    const next = pendingLossRef.current;
    pendingLossRef.current = null;
    setPendingLoss(null);
    if (!next) {
      return;
    }
    if (next.kind === "generate") {
      generation.mutate({
        projectId,
        prompt: next.prompt,
        baseGenerationId: next.baseGenerationId,
      });
      return;
    }
    void openVersion(next.id);
  }

  async function discardVersion(id: string) {
    await deleteGeneration(projectId, id);
    await queryClient.invalidateQueries({ queryKey: ["generations", projectId] });
    if (id === generationId) {
      const next = await getLatestGeneration(projectId);
      queryClient.setQueryData(["generation-latest", projectId], next);
      loadedProject.current = projectId;
      if (next && !generationIsActive(next.status)) {
        loadGeneration(next);
      } else {
        resetWorkspace();
      }
    }
  }

  async function openVersion(id: string) {
    if (id === generationId || openingVersionId) {
      return;
    }
    setOpeningVersionId(id);
    try {
      const record = await getGeneration(projectId, id);
      if (generationIsActive(record.status)) {
        return;
      }
      loadedProject.current = projectId;
      loadGeneration(record);
    } catch (error) {
      toast.error(getErrorMessage(error, "Could not open that version"));
    } finally {
      setOpeningVersionId(null);
    }
  }

  async function saveEdit() {
    if (!generationId || !unsaved || saving) {
      return;
    }
    setSaving(true);
    try {
      const result = await saveGeneration(projectId, generationId, files);
      loadedProject.current = projectId;
      loadGeneration(result);
      queryClient.setQueryData(["generation-latest", projectId], result);
      await queryClient.invalidateQueries({ queryKey: ["generations", projectId] });
      toast.success("Edit saved as a new version");
    } catch (error) {
      toast.error(getErrorMessage(error, "Could not save this edit"));
    } finally {
      setSaving(false);
    }
  }

  async function download() {
    if (!generationId || files.length === 0 || downloading || unsaved) {
      toast(unsaved ? "Save the edit before downloading" : "Generate a UI first");
      return;
    }
    setDownloading(true);
    try {
      await downloadGeneration(projectId, generationId);
    } catch (error) {
      toast.error(getErrorMessage(error, "Could not download this generation"));
    } finally {
      setDownloading(false);
    }
  }

  const showGenerating =
    generation.isPending ||
    (generationIsActive(latest.data?.status) && files.length === 0);

  const activeStatus = generation.isPending
    ? (latest.data?.status ?? "queued")
    : latest.data?.status;

  const buildingPrompt = generation.isPending
    ? (generation.variables?.prompt ?? "")
    : generationIsActive(latest.data?.status)
      ? (latest.data?.prompt ?? "")
      : "";

  useEffect(() => {
    if (!showGenerating) {
      return;
    }
    const startedAt = Date.now();
    let timeoutId = 0;
    const tick = () => {
      setPhaseSnapshot(generationPhase(activeStatus, startedAt, Date.now()));
      timeoutId = window.setTimeout(tick, 400);
    };
    timeoutId = window.setTimeout(tick, 0);
    return () => window.clearTimeout(timeoutId);
  }, [showGenerating, activeStatus]);

  useEffect(() => {
    if (!unsaved) {
      return;
    }
    function onBeforeUnload(event: BeforeUnloadEvent) {
      event.preventDefault();
      event.returnValue = "";
    }
    window.addEventListener("beforeunload", onBeforeUnload);
    return () => window.removeEventListener("beforeunload", onBeforeUnload);
  }, [unsaved]);

  const phase = showGenerating
    ? (phaseSnapshot ?? {
        label: GENERATION_PHASES[0],
        index: 0,
        progress: 8,
      })
    : { label: GENERATION_PHASES[0], index: 0, progress: 0 };

  useEffect(() => {
    function onKeyDown(event: KeyboardEvent) {
      const meta = event.metaKey || event.ctrlKey;
      if (!meta || event.key.toLowerCase() !== "s") {
        return;
      }
      if (!generationId || !unsaved || saving || showGenerating) {
        return;
      }
      event.preventDefault();
      void saveEdit();
    }
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
    // saveEdit closes over the latest editor state each render.
    // eslint-disable-next-line react-hooks/exhaustive-deps -- intentional shortcut binding
  }, [showGenerating, generationId, unsaved, saving, projectId]);

  const publishDisabled =
    !generationId || files.length === 0 || unsaved || showGenerating;
  const repositoryHref = repositoryURL(githubUrl);
  const hasDesign = !showGenerating && !openingVersionId && files.length > 0;
  const editing = Boolean(generationId) && files.length > 0 && !startFresh;

  const activeSections =
    specification?.pages.find((page) => page.route === activePage?.route)
      ?.sections ?? [];

  if (project.isPending) {
    return (
      <div className="flex h-dvh flex-col">
        <div className="flex h-14 items-center gap-3 border-b px-4">
          <Skeleton className="size-7 rounded-lg" />
          <Skeleton className="h-5 w-40" />
        </div>
        <div className="grid flex-1 lg:grid-cols-[360px_minmax(0,1fr)]">
          <div className="hidden flex-col gap-3 border-r p-4 lg:flex">
            <Skeleton className="ml-auto h-16 w-4/5 rounded-2xl" />
            <Skeleton className="h-8 w-2/3" />
            <Skeleton className="mt-auto h-28 w-full rounded-2xl" />
          </div>
          <div className="bg-dot-grid p-6">
            <div className="h-full min-h-[420px] w-full rounded-2xl skeleton-shimmer" />
          </div>
        </div>
      </div>
    );
  }

  if (project.isError || !project.data) {
    return (
      <main className="flex flex-1 flex-col items-center justify-center gap-4 px-6 text-center">
        <p className="text-sm text-muted-foreground">
          {getErrorMessage(project.error, "This project could not be opened.")}
        </p>
        <Button
          variant="outline"
          nativeButton={false}
          render={<Link href="/dashboard" />}
        >
          Back to projects
        </Button>
      </main>
    );
  }

  const detailsRail = (
    <EditorDetailsRail
      projectId={projectId}
      hasImage={Boolean(project.data.hasImage)}
      activePage={activePage}
      activeSections={activeSections}
    />
  );

  return (
    <div className="flex min-h-dvh flex-col lg:h-dvh">
      <header className="relative z-20 flex h-14 shrink-0 items-center gap-2 border-b bg-background/80 px-3 backdrop-blur-xl">
        <Button
          variant="ghost"
          size="icon-sm"
          nativeButton={false}
          render={<Link href="/dashboard" aria-label="Back to projects" />}
        >
          <ArrowLeft />
        </Button>
        <Wordmark href="/dashboard" compact className="hidden sm:inline-flex" />
        <span aria-hidden="true" className="mx-1 hidden h-5 w-px bg-border sm:block" />
        <form
          className="flex min-w-0 flex-1 items-center gap-2 md:flex-none"
          onSubmit={(event) => {
            event.preventDefault();
            saveName();
          }}
        >
          <input
            aria-label="Project name"
            value={name}
            onChange={(event) => setDraftName(event.target.value)}
            onBlur={saveName}
            disabled={rename.isPending}
            size={Math.max(8, Math.min(name.length + 1, 32))}
            className="min-w-0 truncate rounded-md bg-transparent px-2 py-1 text-sm font-semibold outline-none transition-colors hover:bg-muted focus:bg-muted focus:ring-2 focus:ring-ring/30"
          />
          {unsaved ? (
            <span className="inline-flex shrink-0 items-center gap-1.5 rounded-full bg-amber-500/10 px-2 py-0.5 text-[11px] font-medium text-amber-700 dark:text-amber-400">
              <span className="size-1.5 rounded-full bg-amber-500" />
              Unsaved
            </span>
          ) : null}
        </form>

        <div className="absolute left-1/2 hidden -translate-x-1/2 items-center gap-2 lg:flex">
          <Segmented
            label="Canvas"
            value={canvas}
            onChange={(next) => setCanvas(next as "preview" | "source")}
            disabled={!hasDesign}
            items={[
              { id: "preview", label: "Preview", icon: Eye },
              { id: "source", label: "Code", icon: Code2 },
            ]}
          />
          <Segmented
            label="Device"
            value={device}
            onChange={(next) => setDevice(next as Device)}
            disabled={!hasDesign || canvas !== "preview"}
            iconOnly
            items={DEVICES}
          />
        </div>

        <div className="ml-auto flex items-center gap-1.5">
          <ThemeToggle className="hidden sm:inline-flex" />
          {unsaved ? (
            <Button
              size="sm"
              onClick={() => void saveEdit()}
              disabled={saving || showGenerating || !generationId}
              title="Save as a new version (⌘S)"
            >
              {saving ? <Loader2 className="animate-spin" /> : <Save />}
              Save
            </Button>
          ) : null}
          <Button
            variant="ghost"
            size="icon-sm"
            className="hidden md:inline-flex"
            title={unsaved ? "Save the edit before downloading" : "Download ZIP"}
            aria-label="Download ZIP"
            disabled={downloading || showGenerating || files.length === 0 || unsaved}
            onClick={() => void download()}
          >
            {downloading ? <Loader2 className="animate-spin" /> : <Download />}
          </Button>
          {repositoryHref ? (
            <Button
              variant="ghost"
              size="icon-sm"
              className="hidden md:inline-flex"
              title="Open repository"
              aria-label="Open repository"
              nativeButton={false}
              render={<a href={repositoryHref} target="_blank" rel="noreferrer" />}
            >
              <ExternalLink />
            </Button>
          ) : null}
          <Button
            size="sm"
            className="hidden rounded-full bg-foreground px-3 text-background hover:bg-foreground/85 md:inline-flex"
            disabled={publishDisabled}
            onClick={() => setPublishOpen(true)}
          >
            <UploadCloud />
            Publish
          </Button>
          <DropdownMenu>
            <DropdownMenuTrigger
              render={
                <Button variant="ghost" size="icon-sm" className="md:hidden" aria-label="More actions" />
              }
            >
              <MoreHorizontal />
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              <DropdownMenuItem
                disabled={!hasDesign}
                onClick={() => setCanvas(canvas === "preview" ? "source" : "preview")}
              >
                {canvas === "preview" ? "View code" : "View preview"}
              </DropdownMenuItem>
              <DropdownMenuItem
                disabled={downloading || showGenerating || files.length === 0 || unsaved}
                onClick={() => void download()}
              >
                {downloading ? "Downloading…" : "Download ZIP"}
              </DropdownMenuItem>
              <DropdownMenuItem disabled={publishDisabled} onClick={() => setPublishOpen(true)}>
                Publish to GitHub
              </DropdownMenuItem>
              {repositoryHref ? (
                <DropdownMenuItem
                  nativeButton={false}
                  render={<a href={repositoryHref} target="_blank" rel="noreferrer" />}
                >
                  Open repository
                </DropdownMenuItem>
              ) : null}
            </DropdownMenuContent>
          </DropdownMenu>
          <Sheet open={detailsOpen} onOpenChange={setDetailsOpen}>
            <SheetTrigger
              render={
                <Button
                  type="button"
                  variant="ghost"
                  size="icon-sm"
                  className="xl:hidden"
                  aria-label="Page outline"
                />
              }
            >
              <PanelRight />
            </SheetTrigger>
            <SheetContent side="right" className="w-[min(100%,20rem)] overflow-y-auto p-0">
              <SheetHeader>
                <SheetTitle>Page outline</SheetTitle>
              </SheetHeader>
              <div className="px-4 pb-6">{detailsRail}</div>
            </SheetContent>
          </Sheet>
          <AccountMenu />
        </div>
      </header>
      <PublishDialog
        projectId={projectId}
        generationId={generationId}
        githubUrl={githubUrl}
        disabled={publishDisabled}
        onPublished={setGithubUrl}
        open={publishOpen}
        onOpenChange={setPublishOpen}
        hideTrigger
      />

      <div className="flex flex-1 flex-col-reverse lg:grid lg:min-h-0 lg:grid-cols-[360px_minmax(0,1fr)] xl:grid-cols-[360px_minmax(0,1fr)_272px]">
        <aside className="flex min-h-0 flex-col border-t bg-sidebar lg:border-t-0 lg:border-r">
          <ChatPanel
            versions={versions}
            generationId={generationId}
            openingVersionId={openingVersionId}
            onOpenVersion={requestOpenVersion}
            onDiscardVersion={discardVersion}
            building={showGenerating}
            phaseLabel={phase.label}
          >
            {hasDesign ? (
              <div className="flex gap-1.5 overflow-x-auto px-3 pb-2 [scrollbar-width:none]">
                {REFINEMENTS.map((refinement) => (
                  <button
                    key={refinement}
                    type="button"
                    disabled={showGenerating}
                    onClick={() => refine(refinement)}
                    className="inline-flex shrink-0 items-center gap-1 rounded-full border bg-background px-2.5 py-1 text-xs text-muted-foreground transition-all hover:border-primary/40 hover:text-foreground disabled:opacity-50"
                  >
                    <WandSparkles className="size-3 text-primary" />
                    {refinement}
                  </button>
                ))}
              </div>
            ) : null}
            {hasDesign ? (
              <div className="flex items-center justify-between gap-2 px-4 pb-2 text-xs">
                <span className="inline-flex items-center gap-1.5 font-medium text-muted-foreground">
                  {editing ? (
                    <>
                      <PencilLine className="size-3.5 text-primary" />
                      Editing the version on canvas
                    </>
                  ) : (
                    <>
                      <Sparkles className="size-3.5 text-primary" />
                      Starting a new design
                    </>
                  )}
                </span>
                <button
                  type="button"
                  onClick={() => setStartFresh(!startFresh)}
                  className="rounded-md px-1.5 py-0.5 font-medium text-primary transition-colors hover:bg-primary/10"
                >
                  {editing ? "Start fresh instead" : "Edit current instead"}
                </button>
              </div>
            ) : null}
            <div className="px-3 pb-3">
              <PromptComposer
                variant="panel"
                value={prompt}
                onChange={setPrompt}
                options={promptOptions}
                onOptionsChange={setPromptOptions}
                onSubmit={(finalPrompt) => generate(finalPrompt, editing)}
                busy={showGenerating}
                busyLabel={phase.label}
                submitLabel={editing ? "Apply" : "Generate"}
                ideas={editing ? EDIT_IDEAS : CREATE_IDEAS}
              />
            </div>
          </ChatPanel>
        </aside>

        <section className="relative flex min-h-[78vh] flex-col bg-dot-grid lg:min-h-0">
          {hasDesign && pages.length > 1 ? (
            <div className="flex items-center gap-1 overflow-x-auto border-b bg-background/60 px-3 py-2 backdrop-blur [scrollbar-width:none]">
              {pages.map((page) => (
                <button
                  key={page.id}
                  type="button"
                  onClick={() => setActivePage(page.id)}
                  className={cn(
                    "shrink-0 rounded-full px-3 py-1 text-xs font-medium transition-all",
                    page.id === activePage?.id
                      ? "bg-foreground text-background shadow-sm"
                      : "text-muted-foreground hover:bg-muted hover:text-foreground",
                  )}
                >
                  {page.name}
                  <span className="ml-1.5 opacity-50">{page.route}</span>
                </button>
              ))}
              <button
                type="button"
                onClick={() => setPreviewNonce((value) => value + 1)}
                className="ml-auto grid size-7 shrink-0 place-items-center rounded-full text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
                aria-label="Reload preview"
                title="Reload preview"
              >
                <RotateCcw className="size-3.5" />
              </button>
            </div>
          ) : null}

          <div id="forgeflow-preview" className="flex min-h-0 flex-1 flex-col p-3 sm:p-5">
            {showGenerating ? (
              <BuildingState prompt={buildingPrompt} phase={phase} />
            ) : openingVersionId ? (
              <CanvasMessage>
                <Loader2 className="size-5 animate-spin text-primary" />
                <p className="font-medium">Opening this version</p>
                <p className="text-sm text-muted-foreground">
                  The preview will replace what is on the canvas.
                </p>
              </CanvasMessage>
            ) : files.length === 0 ? (
              <EmptyCanvas
                error={
                  generationError ??
                  (latest.isError
                    ? getErrorMessage(latest.error, "Could not load the latest version")
                    : null)
                }
                errorTitle={generationError ? "Generation failed" : "Could not load this project"}
                canRetry={latest.isError || Boolean(prompt.trim())}
                onRetry={latest.isError ? () => void latest.refetch() : generateFromComposer}
                onTemplate={startTemplate}
              />
            ) : canvas === "source" ? (
              <div className="flex min-h-[560px] flex-1 flex-col overflow-hidden rounded-2xl border bg-card shadow-xl lg:min-h-0">
                <SourceView
                  files={files}
                  activePath={activeFilePath}
                  onSelect={setActiveFile}
                  onChange={updateFile}
                />
              </div>
            ) : (
              <DeviceFrame device={device} route={activePage?.route ?? "/"}>
                <LivePreview
                  key={`${generationId ?? "draft"}:${activePage?.route ?? "/"}:${previewNonce}:${files.reduce((total, file) => total + file.code.length, 0)}`}
                  files={files}
                  route={activePage?.route ?? "/"}
                  height="100%"
                  showRefreshButton={false}
                  className="absolute inset-0"
                />
              </DeviceFrame>
            )}
          </div>
        </section>

        <aside className="hidden min-h-0 overflow-y-auto border-l bg-sidebar p-4 xl:block">
          {detailsRail}
        </aside>
      </div>
      <AlertDialog
        open={pendingLoss !== null}
        onOpenChange={(open) => {
          if (!open) {
            setPendingLoss(null);
          }
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Discard unsaved edits?</AlertDialogTitle>
            <AlertDialogDescription>
              Source changes on this version are not saved. Continuing drops them.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Keep editing</AlertDialogCancel>
            <AlertDialogAction variant="destructive" onClick={confirmLoss}>
              Continue
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}

function Segmented({
  label,
  value,
  items,
  onChange,
  disabled,
  iconOnly = false,
}: {
  label: string;
  value: string;
  items: { id: string; label: string; icon: typeof Monitor }[];
  onChange: (id: string) => void;
  disabled?: boolean;
  iconOnly?: boolean;
}) {
  return (
    <div
      role="radiogroup"
      aria-label={label}
      className={cn("flex items-center gap-0.5 rounded-full bg-muted p-0.5", disabled && "opacity-50")}
    >
      {items.map((item) => {
        const selected = value === item.id;
        return (
          <button
            key={item.id}
            type="button"
            role="radio"
            aria-checked={selected}
            aria-label={item.label}
            title={item.label}
            disabled={disabled}
            onClick={() => onChange(item.id)}
            className={cn(
              "inline-flex h-7 items-center gap-1.5 rounded-full text-xs font-medium text-muted-foreground transition-all hover:text-foreground disabled:pointer-events-none",
              iconOnly ? "w-8 justify-center" : "px-3",
              selected && "bg-background text-foreground shadow-sm",
            )}
          >
            <item.icon className="size-3.5" />
            {iconOnly ? null : item.label}
          </button>
        );
      })}
    </div>
  );
}

function DeviceFrame({
  device,
  route,
  children,
}: {
  device: Device;
  route: string;
  children: ReactNode;
}) {
  return (
    <div className="flex min-h-[560px] flex-1 items-stretch justify-center lg:min-h-0">
      <div
        className={cn(
          "flex w-full flex-col overflow-hidden bg-card shadow-2xl shadow-black/10 ring-1 ring-black/5 transition-[max-width,border-radius] duration-500 ease-out dark:ring-white/10",
          device === "desktop" && "max-w-full rounded-2xl",
          device === "tablet" && "max-w-[820px] rounded-[1.75rem] border-[10px] border-zinc-900 dark:border-zinc-800",
          device === "mobile" && "max-w-[400px] rounded-[2.5rem] border-[10px] border-zinc-900 dark:border-zinc-800",
        )}
      >
        {device === "desktop" ? (
          <div className="flex shrink-0 items-center gap-2 border-b bg-muted/50 px-3.5 py-2">
            <span className="size-2.5 rounded-full bg-[#ff5f57]" />
            <span className="size-2.5 rounded-full bg-[#febc2e]" />
            <span className="size-2.5 rounded-full bg-[#28c840]" />
            <span className="mx-auto max-w-xs flex-1 truncate rounded-md bg-background px-3 py-0.5 text-center text-[11px] text-muted-foreground shadow-xs">
              preview.app{route === "/" ? "" : route}
            </span>
            <span className="w-12" />
          </div>
        ) : null}
        {/* The preview is pinned absolutely: a percentage height does not resolve
            through this flex chain and the iframe would fall back to 150px. */}
        <div className="ff-sandpack-fill relative min-h-0 flex-1">
          {children}
        </div>
      </div>
    </div>
  );
}

function CanvasMessage({ children }: { children: ReactNode }) {
  return (
    <div className="flex min-h-[460px] flex-1 flex-col items-center justify-center gap-2 text-center">
      {children}
    </div>
  );
}

function BuildingState({
  prompt,
  phase,
}: {
  prompt: string;
  phase: { label: string; index: number; progress: number };
}) {
  const body = stripDirectives(prompt);
  return (
    <div className="relative flex min-h-[560px] flex-1 items-center justify-center lg:min-h-0">
      <div className="glow-ring relative flex h-full w-full flex-col overflow-hidden rounded-2xl bg-card shadow-2xl">
        <div className="flex shrink-0 items-center gap-2 border-b bg-muted/50 px-3.5 py-2">
          <span className="size-2.5 rounded-full bg-foreground/15" />
          <span className="size-2.5 rounded-full bg-foreground/15" />
          <span className="size-2.5 rounded-full bg-foreground/15" />
        </div>
        <div className="flex flex-1 flex-col gap-5 p-6 opacity-70 sm:p-10">
          <div className="flex items-center justify-between">
            <div className="h-5 w-28 rounded-md skeleton-shimmer" />
            <div className="flex gap-2">
              <div className="h-5 w-14 rounded-md skeleton-shimmer" />
              <div className="h-5 w-14 rounded-md skeleton-shimmer" />
              <div className="h-5 w-20 rounded-full skeleton-shimmer" />
            </div>
          </div>
          <div className="mt-6 grid flex-1 gap-8 md:grid-cols-2">
            <div className="flex flex-col gap-3">
              <div className="h-4 w-24 rounded-full skeleton-shimmer" />
              <div className="h-10 w-full rounded-lg skeleton-shimmer" />
              <div className="h-10 w-4/5 rounded-lg skeleton-shimmer" />
              <div className="h-4 w-11/12 rounded-full skeleton-shimmer" />
              <div className="mt-2 flex gap-3">
                <div className="h-10 w-32 rounded-full skeleton-shimmer" />
                <div className="h-10 w-28 rounded-full skeleton-shimmer" />
              </div>
            </div>
            <div className="hidden rounded-2xl skeleton-shimmer md:block" />
          </div>
          <div className="grid grid-cols-3 gap-4">
            <div className="h-24 rounded-xl skeleton-shimmer" />
            <div className="h-24 rounded-xl skeleton-shimmer" />
            <div className="h-24 rounded-xl skeleton-shimmer" />
          </div>
        </div>
      </div>
      <div className="absolute inset-x-4 bottom-6 mx-auto max-w-md animate-fade-up rounded-2xl border bg-popover/95 p-5 shadow-2xl backdrop-blur-xl sm:inset-x-auto sm:w-full">
        <div className="flex items-center gap-3">
          <span className="relative grid size-9 place-items-center rounded-xl bg-brand-gradient text-white shadow-md shadow-violet-500/30">
            <Sparkles className="size-4 animate-pulse" />
          </span>
          <div className="min-w-0 flex-1">
            <p className="text-sm font-semibold">{phase.label}…</p>
            {body ? <p className="truncate text-xs text-muted-foreground">{body}</p> : null}
          </div>
          <span className="text-xs font-medium tabular-nums text-muted-foreground">{phase.progress}%</span>
        </div>
        <div className="mt-4 h-1.5 overflow-hidden rounded-full bg-muted">
          <div
            className="h-full rounded-full bg-brand-gradient bg-[length:200%_100%] animate-gradient-pan transition-[width] duration-500 ease-out"
            style={{ width: `${phase.progress}%` }}
          />
        </div>
        <ol className="mt-4 grid grid-cols-2 gap-x-4 gap-y-2 sm:grid-cols-4">
          {GENERATION_PHASES.map((label, index) => {
            const done = index < phase.index;
            const current = index === phase.index;
            return (
              <li
                key={label}
                className={cn(
                  "flex items-center gap-1.5 text-[11px] leading-tight transition-colors duration-300",
                  current ? "font-medium text-foreground" : done ? "text-foreground/70" : "text-muted-foreground",
                )}
              >
                <span
                  className={cn(
                    "grid size-3.5 shrink-0 place-items-center rounded-full transition-colors duration-300",
                    done ? "bg-primary text-primary-foreground" : current ? "bg-primary/20" : "bg-muted",
                  )}
                >
                  {done ? <Check className="size-2.5" /> : current ? <span className="size-1.5 animate-pulse rounded-full bg-primary" /> : null}
                </span>
                {label}
              </li>
            );
          })}
        </ol>
      </div>
    </div>
  );
}

function EmptyCanvas({
  error,
  errorTitle,
  canRetry,
  onRetry,
  onTemplate,
}: {
  error: string | null;
  errorTitle: string;
  canRetry: boolean;
  onRetry: () => void;
  onTemplate: (text: string) => void;
}) {
  return (
    <div className="flex min-h-[560px] flex-1 items-center justify-center py-6 lg:min-h-0">
      <div className="w-full max-w-3xl animate-fade-up">
        {error ? (
          <div className="mx-auto mb-8 flex max-w-lg items-start gap-3 rounded-2xl border border-destructive/30 bg-destructive/5 p-4">
            <AlertCircle className="mt-0.5 size-5 shrink-0 text-destructive" />
            <div className="min-w-0 flex-1">
              <p className="font-semibold">{errorTitle}</p>
              <p className="mt-1 text-sm text-muted-foreground">{error}</p>
            </div>
            <Button type="button" size="sm" onClick={onRetry} disabled={!canRetry}>
              <RotateCcw />
              Try again
            </Button>
          </div>
        ) : null}
        <div className="text-center">
          <h2 className="text-3xl font-semibold tracking-[-0.035em]">
            Start from a{" "}
            <span className="font-serif-accent text-brand-gradient pr-1">layout</span>
          </h2>
          <p className="mt-2 text-sm text-muted-foreground">
            Pick one and it starts building, or describe your own in the panel.
          </p>
        </div>
        <ul className="mt-8 grid grid-cols-2 gap-4 md:grid-cols-4">
          {examplePrompts.map((example, index) => (
            <li key={example.id} className="animate-fade-up" style={{ animationDelay: `${index * 60}ms` }}>
              <button
                type="button"
                onClick={() => onTemplate(example.text)}
                className="group w-full rounded-2xl border bg-card p-2.5 text-left shadow-sm transition-all hover:-translate-y-1 hover:border-primary/30 hover:shadow-xl hover:shadow-violet-500/10"
              >
                <TemplateThumb kind={example.id} className="rounded-lg shadow-none" />
                <p className="mt-2.5 px-1 text-sm font-semibold">{example.label}</p>
                <p className="mt-0.5 px-1 pb-1 text-xs text-muted-foreground">{example.blurb}</p>
              </button>
            </li>
          ))}
        </ul>
      </div>
    </div>
  );
}

function ChatPanel({
  versions,
  generationId,
  openingVersionId,
  onOpenVersion,
  onDiscardVersion,
  building,
  phaseLabel,
  children,
}: {
  versions: UseQueryResult<GenerationSummary[]>;
  generationId: string | null;
  openingVersionId: string | null;
  onOpenVersion: (id: string) => void;
  onDiscardVersion: (id: string) => Promise<void>;
  building: boolean;
  phaseLabel: string;
  children: ReactNode;
}) {
  const scrollRef = useRef<HTMLDivElement>(null);
  const thread = [...(versions.data ?? [])].reverse();
  const lastId = thread.at(-1)?.id;

  useEffect(() => {
    const node = scrollRef.current;
    if (node) {
      node.scrollTo({ top: node.scrollHeight, behavior: "smooth" });
    }
  }, [lastId, building]);

  return (
    <>
      <div className="flex shrink-0 items-center justify-between px-4 pt-3 pb-2">
        <p className="text-xs font-semibold tracking-wide text-muted-foreground uppercase">
          Versions
        </p>
        {thread.length ? (
          <span className="rounded-full bg-muted px-2 py-0.5 text-[11px] font-medium tabular-nums text-muted-foreground">
            {thread.length}
          </span>
        ) : null}
      </div>
      <div ref={scrollRef} className="max-h-[40vh] min-h-0 flex-1 overflow-y-auto px-3 pb-3 lg:max-h-none">
        {versions.isPending ? (
          <div className="flex flex-col gap-3" aria-busy="true">
            <Skeleton className="ml-auto h-14 w-4/5 rounded-2xl" />
            <Skeleton className="h-6 w-1/2" />
          </div>
        ) : null}
        {versions.isError ? (
          <p className="px-1 text-sm text-destructive">
            {getErrorMessage(versions.error, "Versions could not be loaded")}
          </p>
        ) : null}
        {versions.data && versions.data.length === 0 && !building ? (
          <div className="mt-6 flex flex-col items-center px-4 text-center">
            <span className="grid size-10 place-items-center rounded-xl bg-accent text-accent-foreground">
              <Sparkles className="size-4" />
            </span>
            <p className="mt-3 text-sm font-semibold">Describe the first page</p>
            <p className="mt-1 text-xs leading-5 text-muted-foreground">
              Each prompt becomes a version here. Use Enhance to turn a short
              idea into a full brief, and Style to set the look.
            </p>
          </div>
        ) : null}
        {thread.length ? (
          <ol className="flex flex-col gap-4">
            {thread.map((version) => (
              <VersionMessage
                key={version.id}
                version={version}
                selected={version.id === generationId}
                opening={openingVersionId === version.id}
                phaseLabel={phaseLabel}
                onOpen={() => onOpenVersion(version.id)}
                onDiscard={() => onDiscardVersion(version.id)}
              />
            ))}
          </ol>
        ) : null}
      </div>
      <div className="shrink-0 border-t bg-sidebar pt-3">{children}</div>
    </>
  );
}

function VersionMessage({
  version,
  selected,
  opening,
  phaseLabel,
  onOpen,
  onDiscard,
}: {
  version: GenerationSummary;
  selected: boolean;
  opening: boolean;
  phaseLabel: string;
  onOpen: () => void;
  onDiscard: () => Promise<void>;
}) {
  const [open, setOpen] = useState(false);
  const [removing, setRemoving] = useState(false);
  const [expanded, setExpanded] = useState(false);
  const running = generationIsActive(version.status);
  const failed = version.status === "failed";
  const edited = version.prompt.startsWith("Edited: ");
  const body = stripDirectives(version.prompt.replace(/^Edited:\s*/, ""));
  const chips = optionLabels(parsePromptOptions(version.prompt));
  const long = body.length > 160;

  async function remove() {
    if (removing) {
      return;
    }
    setRemoving(true);
    try {
      await onDiscard();
      toast.success("Version removed");
      setOpen(false);
    } catch (error) {
      toast.error(getErrorMessage(error, "Could not remove that version"));
    } finally {
      setRemoving(false);
    }
  }

  return (
    <li className="flex animate-fade-up flex-col gap-1.5">
      <div className="ml-6 self-end rounded-2xl rounded-br-md bg-primary px-3.5 py-2.5 text-sm leading-6 text-primary-foreground shadow-sm">
        {edited ? (
          <span className="mb-1 inline-flex items-center gap-1 rounded-full bg-white/15 px-2 py-0.5 text-[11px] font-medium">
            <Code2 className="size-3" />
            Source edit
          </span>
        ) : null}
        <p className={cn("break-words whitespace-pre-wrap", long && !expanded && "line-clamp-4")}>{body}</p>
        {long ? (
          <button
            type="button"
            onClick={() => setExpanded(!expanded)}
            className="mt-1 text-xs font-medium underline-offset-2 opacity-80 hover:underline"
          >
            {expanded ? "Show less" : "Show more"}
          </button>
        ) : null}
        {chips.length ? (
          <div className="mt-2 flex flex-wrap gap-1">
            {chips.map((chip) => (
              <span key={chip.key} className="rounded-full bg-white/15 px-2 py-0.5 text-[11px]">
                {chip.label}
              </span>
            ))}
          </div>
        ) : null}
      </div>
      <div
        className={cn(
          "flex items-center gap-2 rounded-xl border px-2.5 py-1.5 text-xs transition-colors",
          selected ? "border-primary/40 bg-accent/50" : "bg-background",
        )}
      >
        <span
          className={cn(
            "grid size-5 shrink-0 place-items-center rounded-md",
            running ? "bg-amber-500/15 text-amber-600" : failed ? "bg-destructive/10 text-destructive" : "bg-emerald-500/15 text-emerald-600",
          )}
        >
          {running ? <Loader2 className="size-3 animate-spin" /> : failed ? <AlertCircle className="size-3" /> : <Check className="size-3" />}
        </span>
        <span className="min-w-0 flex-1 truncate">
          <span className="font-medium">
            {running ? `${phaseLabel}…` : failed ? "Failed" : selected ? "On canvas" : "Ready"}
          </span>
          <span className="text-muted-foreground"> · {relativeTime(version.createdAt)}</span>
        </span>
        {!selected && !running ? (
          <button
            type="button"
            onClick={onOpen}
            disabled={opening}
            className="rounded-md px-2 py-0.5 font-medium text-primary transition-colors hover:bg-primary/10 disabled:opacity-50"
          >
            {opening ? "Opening…" : "Open"}
          </button>
        ) : null}
        {selected && !running ? (
          <AlertDialog open={open} onOpenChange={setOpen}>
            <AlertDialogTrigger
              render={
                <button
                  type="button"
                  aria-label="Discard this version"
                  title="Discard this version"
                  className="grid size-6 place-items-center rounded-md text-muted-foreground transition-colors hover:bg-destructive/10 hover:text-destructive"
                />
              }
            >
              <Trash2 className="size-3.5" />
            </AlertDialogTrigger>
            <AlertDialogContent>
              <AlertDialogHeader>
                <AlertDialogTitle>Discard this version?</AlertDialogTitle>
                <AlertDialogDescription>
                  This removes the version from the project. Other versions stay,
                  and a published GitHub repository is left in place.
                </AlertDialogDescription>
              </AlertDialogHeader>
              <AlertDialogFooter>
                <AlertDialogCancel>Cancel</AlertDialogCancel>
                <AlertDialogAction
                  variant="destructive"
                  disabled={removing}
                  onClick={() => void remove()}
                >
                  {removing ? "Removing…" : "Discard"}
                </AlertDialogAction>
              </AlertDialogFooter>
            </AlertDialogContent>
          </AlertDialog>
        ) : null}
      </div>
    </li>
  );
}

function relativeTime(value: string) {
  const seconds = Math.round((Date.now() - new Date(value).getTime()) / 1000);
  if (seconds < 45) {
    return "just now";
  }
  const format = new Intl.RelativeTimeFormat("en", { numeric: "auto" });
  const ranges: Array<[Intl.RelativeTimeFormatUnit, number]> = [
    ["day", 86400],
    ["hour", 3600],
    ["minute", 60],
  ];
  for (const [unit, size] of ranges) {
    if (seconds >= size) {
      return format.format(-Math.round(seconds / size), unit);
    }
  }
  return "just now";
}

function EditorDetailsRail({
  projectId,
  hasImage,
  activePage,
  activeSections,
}: {
  projectId: string;
  hasImage: boolean;
  activePage?: EditorPage;
  activeSections: { type: string; title?: string }[];
}) {
  return (
    <>
      <ProjectImage projectId={projectId} hasImage={hasImage} />
      <p className="mb-3 text-xs font-semibold tracking-wide text-muted-foreground uppercase">
        Page outline
      </p>
      {activePage ? (
        <div className="text-sm">
          <p className="font-semibold">{activePage.name}</p>
          <p className="mt-0.5 font-mono text-xs text-muted-foreground">{activePage.route}</p>
          {activeSections.length > 0 ? (
            <ol className="relative mt-4 space-y-1 before:absolute before:top-3 before:bottom-3 before:left-[11px] before:w-px before:bg-border">
              {activeSections.map((section, index) => (
                <li
                  key={`${section.type}-${index}`}
                  className="relative flex animate-fade-up gap-3 rounded-lg p-1.5 transition-colors hover:bg-muted/60"
                  style={{ animationDelay: `${index * 40}ms` }}
                >
                  <span className="relative z-10 mt-0.5 grid size-[11px] shrink-0 translate-x-[5px] place-items-center rounded-full border-2 border-primary bg-background" />
                  <span className="min-w-0 pl-1">
                    <span className="block text-xs font-semibold capitalize">{section.type}</span>
                    {section.title ? (
                      <span className="mt-0.5 block truncate text-xs text-muted-foreground">
                        {section.title}
                      </span>
                    ) : null}
                  </span>
                </li>
              ))}
            </ol>
          ) : (
            <p className="mt-4 text-muted-foreground">No sections yet.</p>
          )}
        </div>
      ) : null}
    </>
  );
}
