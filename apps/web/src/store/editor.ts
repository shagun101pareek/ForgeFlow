import { create } from "zustand";

import {
  emptyPromptOptions,
  parsePromptOptions,
  stripDirectives,
  type PromptOptions,
} from "@/features/generation/prompt-options";
import type { GenerationResult, UISpecification } from "@/services/generation";

/** Splits a saved prompt into the editable text and its style options. */
function splitPrompt(raw: string) {
  return {
    prompt: stripDirectives(raw.replace(/^Edited:\s*/, "")),
    promptOptions: parsePromptOptions(raw),
  };
}

type EditorFile = {
  path: string;
  code: string;
  language?: string;
};

export type EditorPage = {
  id: string;
  name: string;
  route: string;
};

export const defaultEditorPages: EditorPage[] = [
  { id: "home", name: "Home", route: "/" },
  { id: "about", name: "About", route: "/about" },
  { id: "pricing", name: "Pricing", route: "/pricing" },
];

type EditorState = {
  files: EditorFile[];
  activeFilePath: string | null;
  pages: EditorPage[];
  activePageId: string;
  prompt: string;
  promptOptions: PromptOptions;
  specification: UISpecification | null;
  generationId: string | null;
  generationError: string | null;
  githubUrl: string;
  savedFiles: string;
  setFiles: (files: EditorFile[]) => void;
  setActiveFile: (path: string | null) => void;
  updateFile: (path: string, code: string) => void;
  setActivePage: (id: string) => void;
  setPrompt: (prompt: string) => void;
  setPromptOptions: (options: PromptOptions) => void;
  loadGeneration: (generation: GenerationResult) => void;
  setGithubUrl: (url: string) => void;
  resetWorkspace: () => void;
};

export const useEditorStore = create<EditorState>((set) => ({
  files: [],
  activeFilePath: null,
  pages: defaultEditorPages,
  activePageId: defaultEditorPages[0].id,
  prompt: "",
  promptOptions: emptyPromptOptions,
  specification: null,
  generationId: null,
  generationError: null,
  githubUrl: "",
  savedFiles: "[]",
  setFiles: (files) =>
    set({
      files,
      activeFilePath: files[0]?.path ?? null,
    }),
  setActiveFile: (path) => set({ activeFilePath: path }),
  updateFile: (path, code) =>
    set((state) => ({
      files: state.files.map((file) =>
        file.path === path ? { ...file, code } : file,
      ),
    })),
  setActivePage: (id) => set({ activePageId: id }),
  setPrompt: (prompt) => set({ prompt }),
  setPromptOptions: (promptOptions) => set({ promptOptions }),
  loadGeneration: (generation) => {
    if (generation.status === "failed") {
      set({
        generationId: generation.id,
        ...splitPrompt(generation.prompt),
        specification: null,
        files: [],
        activeFilePath: null,
        generationError: generation.error || "Generation failed",
        githubUrl: "",
        savedFiles: "[]",
      });
      return;
    }
    if (generation.status !== "completed") {
      return;
    }
    // A finished version empties the composer: the next prompt is an edit,
    // and the version's own prompt stays visible in the thread.
    const pages = (generation.specification.pages ?? []).map((page) => ({
      id: page.route === "/" ? "home" : page.route.replace(/^\//, "").replaceAll("/", "-"),
      name: page.name,
      route: page.route,
    }));
    set({
      generationId: generation.id,
      prompt: "",
      promptOptions: emptyPromptOptions,
      specification: generation.specification,
      files: generation.files,
      activeFilePath: generation.files[0]?.path ?? null,
      pages: pages.length > 0 ? pages : defaultEditorPages,
      activePageId: pages[0]?.id ?? defaultEditorPages[0].id,
      generationError: null,
      githubUrl: generation.githubUrl ?? "",
      savedFiles: JSON.stringify(generation.files),
    });
  },
  setGithubUrl: (url) => set({ githubUrl: url }),
  resetWorkspace: () =>
    set({
      files: [],
      activeFilePath: null,
      pages: defaultEditorPages,
      activePageId: defaultEditorPages[0].id,
      prompt: "",
      promptOptions: emptyPromptOptions,
      specification: null,
      generationId: null,
      generationError: null,
      githubUrl: "",
      savedFiles: "[]",
    }),
}));
