"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, type ReactNode } from "react";

import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { getErrorMessage, isUnauthorized } from "@/lib/api-error";
import { me } from "@/services/auth";
import { useAuthStore } from "@/store/auth";

export function RequireAuth({ children }: { children: ReactNode }) {
  const router = useRouter();
  const token = useAuthStore((state) => state.token);
  const hasHydrated = useAuthStore((state) => state.hasHydrated);
  const setAuth = useAuthStore((state) => state.setAuth);
  const clearAuth = useAuthStore((state) => state.clearAuth);

  const profile = useQuery({
    queryKey: ["me", token],
    queryFn: me,
    enabled: hasHydrated && Boolean(token),
    retry: false,
  });

  useEffect(() => {
    if (profile.data && token) {
      setAuth(token, profile.data);
    }
  }, [profile.data, setAuth, token]);

  useEffect(() => {
    if (!hasHydrated || token || profile.isError || profile.fetchStatus === "fetching") {
      return;
    }
    router.replace("/login");
  }, [hasHydrated, profile.fetchStatus, profile.isError, router, token]);

  if (!hasHydrated || (!token && !profile.isError)) {
    return <AuthLoading />;
  }

  if (token && profile.isPending) {
    return <AuthLoading />;
  }

  const unauthorized = isUnauthorized(profile.error);
  const failure = profile.isError
    ? getErrorMessage(
        profile.error,
        unauthorized ? "Your session is not valid" : "Could not reach your account",
      )
    : null;

  return (
    <>
      {failure ? (
        <div className="flex flex-wrap items-center gap-3 border-b border-destructive/30 bg-destructive/10 px-4 py-2.5 text-sm text-destructive">
          <p className="min-w-0 flex-1">{failure}</p>
          <Button
            type="button"
            size="sm"
            variant="outline"
            onClick={() => void profile.refetch()}
          >
            Retry
          </Button>
          {unauthorized ? (
            <Button
              type="button"
              size="sm"
              variant="outline"
              onClick={() => {
                clearAuth();
                router.push("/login");
              }}
            >
              Log in
            </Button>
          ) : (
            <Button
              variant="outline"
              size="sm"
              nativeButton={false}
              render={<Link href="/login" />}
            >
              Log in
            </Button>
          )}
        </div>
      ) : null}
      {token ? children : <AuthLoading />}
    </>
  );
}

function AuthLoading() {
  return (
    <main className="mx-auto flex w-full max-w-md flex-1 flex-col justify-center gap-3 px-6 py-24">
      <Skeleton className="h-8 w-40" />
      <Skeleton className="h-4 w-full" />
      <Skeleton className="h-4 w-3/4" />
    </main>
  );
}
