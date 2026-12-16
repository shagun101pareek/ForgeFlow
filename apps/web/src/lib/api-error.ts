import axios from "axios";

function readBodyMessage(data: unknown) {
  if (typeof data === "string") {
    const text = data.trim();
    if (!text || text.startsWith("<")) {
      return "";
    }
    return text.slice(0, 300);
  }
  if (!data || typeof data !== "object") {
    return "";
  }
  const record = data as { error?: unknown; detail?: unknown };
  const error = typeof record.error === "string" ? record.error.trim() : "";
  const detail = typeof record.detail === "string" ? record.detail.trim() : "";
  if (error && detail && !error.includes(detail)) {
    return `${error} (${detail})`;
  }
  return error || detail;
}

export function isUnauthorized(error: unknown) {
  return axios.isAxiosError(error) && error.response?.status === 401;
}

/** Message safe to show in the UI. The same text is in the failed response body. */
export function getErrorMessage(error: unknown, fallback: string) {
  if (axios.isAxiosError(error)) {
    const fromBody = readBodyMessage(error.response?.data);
    if (fromBody) {
      return fromBody;
    }
    const method = error.config?.method?.toUpperCase() ?? "REQUEST";
    const url = error.config?.url ?? "/api/v1";
    if (!error.response) {
      return `${fallback} (${method} ${url}: ${error.message})`;
    }
    return `${fallback} (${error.response.status} ${method} ${url})`;
  }
  if (error instanceof Error && error.message.trim()) {
    return error.message;
  }
  return fallback;
}
