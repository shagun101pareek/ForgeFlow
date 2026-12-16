import { QueryClient } from "@tanstack/react-query";

export function createQueryClient() {
  return new QueryClient({
    defaultOptions: {
      queries: {
        staleTime: 60_000,
        refetchOnWindowFocus: false,
        retry: 1,
        // Always send the request. "online" mode drops it, so the network tab
        // stays empty while the page looks failed.
        networkMode: "always",
      },
      mutations: {
        retry: 0,
        networkMode: "always",
      },
    },
  });
}
