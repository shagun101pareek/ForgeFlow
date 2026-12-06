"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { toast } from "sonner";

import { getErrorMessage } from "@/lib/api-error";
import { enqueueGeneration } from "@/services/generation";
import { createProject } from "@/services/projects";

import { deriveProjectName } from "./prompt-options";

/**
 * Creates a project named after the prompt, queues its first generation, and
 * opens the editor, which picks up the running job and shows it building.
 */
export function useStartDesign() {
  const router = useRouter();
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (prompt: string) => {
      const project = await createProject({ name: deriveProjectName(prompt) });
      try {
        await enqueueGeneration({ projectId: project.id, prompt });
      } catch (error) {
        toast.error(getErrorMessage(error, "The project was created, but generation did not start"));
      }
      return project;
    },
    onSuccess: async (project) => {
      await queryClient.invalidateQueries({ queryKey: ["projects"] });
      router.push(`/projects/${project.id}`);
    },
    onError: (error) => {
      toast.error(getErrorMessage(error, "Could not start this design"));
    },
  });
}
