"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect } from "react";

import { Button } from "@/components/ui/button";
import { useAuthStore } from "@/store/auth";

export function HomeActions() {
  const router = useRouter();
  const token = useAuthStore((state) => state.token);
  const hasHydrated = useAuthStore((state) => state.hasHydrated);

  useEffect(() => {
    if (hasHydrated && token) {
      router.replace("/dashboard");
    }
  }, [hasHydrated, router, token]);

  return (
    <div className="flex items-center gap-1.5">
      <Button variant="ghost" nativeButton={false} render={<Link href="/login" />}>
        Log in
      </Button>
      <Button
        nativeButton={false}
        render={<Link href="/signup" />}
        className="rounded-full px-3.5"
      >
        Get started
      </Button>
    </div>
  );
}
