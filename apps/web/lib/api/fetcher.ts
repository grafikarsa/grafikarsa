export interface Problem {
  type: string;
  title: string;
  status: number;
  code: string;
  detail?: string;
  requestId?: string;
  errors?: Array<{ field: string; message: string }>;
}

const DEFAULT_ERROR_MESSAGE = "Terjadi kesalahan. Coba lagi.";

export class ApiError extends Error {
  readonly status: number;
  readonly problem?: Problem;

  constructor(status: number, problem?: Problem) {
    super(problem?.title || DEFAULT_ERROR_MESSAGE);
    this.name = "ApiError";
    this.status = status;
    this.problem = problem;
  }
}

function resolveBaseUrl(): string {
  if (typeof window === "undefined") {
    return process.env.GK_INTERNAL_API_URL ?? "http://localhost:8091/api/v1";
  }

  return "/api/v1";
}

function buildUrl(url: string): string {
  if (/^https?:\/\//.test(url)) {
    return url;
  }

  const baseUrl = resolveBaseUrl();
  return `${baseUrl}${url.startsWith("/") ? url : `/${url}`}`;
}

function readCsrfToken(): string | undefined {
  if (typeof document === "undefined") {
    return undefined;
  }

  const name = "__Host-gk_csrf=";
  const cookie = document.cookie
    .split("; ")
    .find((entry) => entry.startsWith(name));

  return cookie?.slice(name.length);
}

function isProblem(value: unknown): value is Problem {
  if (typeof value !== "object" || value === null) {
    return false;
  }

  const candidate = value as Partial<Problem>;
  return (
    typeof candidate.type === "string" &&
    typeof candidate.title === "string" &&
    typeof candidate.status === "number" &&
    typeof candidate.code === "string"
  );
}

async function readProblem(response: Response): Promise<Problem | undefined> {
  const contentType = response.headers.get("content-type") ?? "";

  if (!contentType.includes("json")) {
    return undefined;
  }

  try {
    const body: unknown = await response.json();
    return isProblem(body) ? body : undefined;
  } catch {
    return undefined;
  }
}

export async function customFetch<T>(
  url: string,
  options: RequestInit = {},
): Promise<T> {
  const headers = new Headers(options.headers);
  headers.set("Accept", "application/json");

  const method = (options.method ?? "GET").toUpperCase();
  if (method !== "GET" && method !== "HEAD") {
    const csrfToken = readCsrfToken();
    if (csrfToken) {
      headers.set("X-CSRF-Token", csrfToken);
    }
  }

  const response = await fetch(buildUrl(url), {
    ...options,
    headers,
    credentials: "include",
  });

  if (!response.ok) {
    const problem = await readProblem(response);
    throw new ApiError(response.status, problem);
  }

  if (response.status === 204) {
    return undefined as T;
  }

  const contentType = response.headers.get("content-type") ?? "";
  if (contentType.includes("json")) {
    return (await response.json()) as T;
  }

  return undefined as T;
}
