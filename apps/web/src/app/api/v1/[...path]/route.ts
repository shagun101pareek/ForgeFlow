import { NextResponse, type NextRequest } from "next/server";

export const dynamic = "force-dynamic";
export const runtime = "nodejs";

const SKIP_REQUEST_HEADERS = new Set([
  "connection",
  "keep-alive",
  "transfer-encoding",
  "upgrade",
  "host",
  "content-length",
  "accept-encoding",
]);

const SKIP_RESPONSE_HEADERS = new Set([
  "connection",
  "keep-alive",
  "transfer-encoding",
  "content-length",
]);

function apiOrigin() {
  const configured =
    process.env.API_URL ||
    process.env.NEXT_PUBLIC_API_URL ||
    "http://127.0.0.1:8080";
  return configured.replace(/\/+$/, "");
}

function describeUpstream(target: string) {
  try {
    const url = new URL(target);
    url.username = "";
    url.password = "";
    url.search = "";
    return url.toString();
  } catch {
    return target;
  }
}

function errorPayload(
  status: number,
  method: string,
  path: string,
  upstream: string,
  payload: ArrayBuffer,
  fallback: string,
) {
  const text = new TextDecoder().decode(payload).trim();
  let parsed: Record<string, unknown> | null = null;
  if (text.startsWith("{")) {
    try {
      const value: unknown = JSON.parse(text);
      if (value && typeof value === "object" && !Array.isArray(value)) {
        parsed = value as Record<string, unknown>;
      }
    } catch {
      parsed = null;
    }
  }

  const fromBody = typeof parsed?.error === "string" ? parsed.error.trim() : "";
  const error =
    fromBody ||
    (text && !text.startsWith("<") ? text.slice(0, 300) : "") ||
    fallback;
  const detail =
    text.startsWith("<") && !fromBody
      ? "The API returned an HTML error page."
      : typeof parsed?.detail === "string"
        ? parsed.detail
        : undefined;

  return {
    ...parsed,
    error,
    ...(detail ? { detail } : {}),
    status,
    method,
    path,
    upstream,
  };
}

async function proxy(
  request: NextRequest,
  context: { params: Promise<{ path: string[] }> },
) {
  const { path } = await context.params;
  const apiPath = `/api/v1/${path.join("/")}`;
  const target = `${apiOrigin()}${apiPath}${request.nextUrl.search}`;
  const upstream = describeUpstream(target);
  const headers = new Headers();
  request.headers.forEach((value, key) => {
    if (!SKIP_REQUEST_HEADERS.has(key.toLowerCase())) {
      headers.set(key, value);
    }
  });

  const method = request.method.toUpperCase();
  const body =
    method === "GET" || method === "HEAD" ? undefined : await request.arrayBuffer();

  try {
    const response = await fetch(target, {
      method,
      headers,
      body,
      cache: "no-store",
      redirect: "manual",
    });
    const payload = await response.arrayBuffer();

    if (response.status >= 400) {
      return NextResponse.json(
        errorPayload(
          response.status,
          method,
          apiPath,
          upstream,
          payload,
          response.statusText || "Request failed",
        ),
        {
          status: response.status,
          headers: { "cache-control": "no-store" },
        },
      );
    }

    const responseHeaders = new Headers();
    response.headers.forEach((value, key) => {
      if (!SKIP_RESPONSE_HEADERS.has(key.toLowerCase())) {
        responseHeaders.set(key, value);
      }
    });
    responseHeaders.set("cache-control", "no-store");

    if (response.status === 204 || response.status === 205) {
      return new NextResponse(null, {
        status: response.status,
        headers: responseHeaders,
      });
    }

    return new NextResponse(payload, {
      status: response.status,
      headers: responseHeaders,
    });
  } catch (error) {
    const detail = error instanceof Error ? error.message : "unknown error";
    return NextResponse.json(
      {
        error: "Could not reach the ForgeFlow API",
        detail,
        status: 502,
        method,
        path: apiPath,
        upstream,
      },
      { status: 502, headers: { "cache-control": "no-store" } },
    );
  }
}

export const GET = proxy;
export const POST = proxy;
export const PUT = proxy;
export const PATCH = proxy;
export const DELETE = proxy;
