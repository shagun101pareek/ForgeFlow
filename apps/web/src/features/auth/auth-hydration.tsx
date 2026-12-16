"use client";

import { useEffect } from "react";

import { useAuthStore } from "@/store/auth";

export function AuthHydration() {
  useEffect(() => {
    const finish = () => {
      const { token } = useAuthStore.getState();
      if (token) {
        window.localStorage.setItem("forgeflow_token", token);
      }
      useAuthStore.getState().setHasHydrated(true);
    };

    const unsubscribe = useAuthStore.persist.onFinishHydration(finish);
    if (useAuthStore.persist.hasHydrated()) {
      finish();
    } else {
      void Promise.resolve(useAuthStore.persist.rehydrate()).finally(finish);
    }

    return () => {
      unsubscribe();
    };
  }, []);

  return null;
}
