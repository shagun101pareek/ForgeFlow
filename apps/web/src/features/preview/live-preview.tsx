"use client";

import {
  SandpackLayout,
  SandpackPreview,
  SandpackProvider,
} from "@codesandbox/sandpack-react";
import { useTheme } from "next-themes";

import type { GeneratedFile } from "@/services/generation";

/** Faster Sandpack bundler + longer handshake window (avoids common TIME_OUT). */
const SANDPACK_OPTIONS = {
  bundlerURL: "https://sandpack-bundler.codesandbox.io",
  bundlerTimeOut: 120_000,
  autorun: true,
  recompileMode: "immediate" as const,
  recompileDelay: 200,
};

export function LivePreview({
  files,
  route,
  height = 560,
  showRefreshButton = true,
  showNavigator = false,
  theme: themeProp,
  className,
}: {
  files: GeneratedFile[];
  route: string;
  height?: number | string;
  showRefreshButton?: boolean;
  showNavigator?: boolean;
  theme?: "light" | "dark";
  className?: string;
}) {
  const { resolvedTheme } = useTheme();
  const theme =
    themeProp ?? (resolvedTheme === "dark" ? "dark" : "light");
  const prepared = files.map((file) =>
    file.path === "/App.js"
      ? {
          ...file,
          code: file.code.replace(
            /const INITIAL_ROUTE = ".*?";/,
            `const INITIAL_ROUTE = ${JSON.stringify(route)};`,
          ),
        }
      : file,
  );
  const sandpackFiles = Object.fromEntries(
    prepared.map((file) => [file.path, file.code]),
  );
  const frameHeight =
    typeof height === "number" ? height : undefined;
  // Remount when route/files change so a timed-out iframe can recover.
  const instanceKey = `${route}:${prepared.map((file) => `${file.path}:${file.code.length}`).join("|")}`;

  return (
    <div
      className={className}
      style={{
        height: typeof height === "string" ? height : frameHeight,
        minHeight: frameHeight,
      }}
    >
      <SandpackProvider
        key={instanceKey}
        template="react"
        theme={theme}
        files={sandpackFiles}
        options={SANDPACK_OPTIONS}
      >
        <SandpackLayout
          style={{
            height: "100%",
            minHeight: frameHeight,
            border: 0,
            borderRadius: 0,
          }}
        >
          <SandpackPreview
            style={{ height: "100%", minHeight: frameHeight }}
            showOpenInCodeSandbox={false}
            showRefreshButton={showRefreshButton}
            showNavigator={showNavigator}
          />
        </SandpackLayout>
      </SandpackProvider>
    </div>
  );
}
