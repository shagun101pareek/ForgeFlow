import axios from "axios";

import { useAuthStore } from "@/store/auth";

export const api = axios.create({
  // Same origin. The Next route at /api/v1 proxies to the ForgeFlow API and
  // turns connection failures into a JSON body visible in the network tab.
  baseURL: "",
  headers: {
    "Content-Type": "application/json",
  },
  timeout: 30_000,
});

api.interceptors.request.use((config) => {
  if (typeof window !== "undefined") {
    const token =
      useAuthStore.getState().token ??
      window.localStorage.getItem("forgeflow_token");
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
  }
  return config;
});

api.interceptors.response.use(
  (response) => response,
  (error: unknown) => Promise.reject(error),
);
