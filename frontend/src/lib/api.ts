import { authStore } from "@/store/auth";
import { TOKEN_KEY } from "@/lib/auth-constants";

export const LOGIN_PATH = "/login";

export function redirectToLoginOn401(): void {
  if (typeof window === "undefined") return;
  clearToken();
  window.location.href = LOGIN_PATH;
}

export function getApiBaseUrl(): string {
  if (typeof window !== "undefined") {
    return (process.env.NEXT_PUBLIC_API_BASE_URL ?? "").replace(/\/$/, "") || "http://localhost:8080";
  }
  return process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://localhost:8080";
}

export function getToken(): string | null {
  if (typeof window === "undefined") return null;
  return localStorage.getItem(TOKEN_KEY);
}

export function setToken(token: string): void {
  if (typeof window === "undefined") return;
  localStorage.setItem(TOKEN_KEY, token);
  authStore.getState().setHasToken(true);
}

export function clearToken(): void {
  if (typeof window === "undefined") return;
  localStorage.removeItem(TOKEN_KEY);
  authStore.getState().setHasToken(false);
}

export interface ApiError {
  error: string;
}

async function handleResponse<T>(res: Response): Promise<T> {
  const data = (await res.json().catch(() => ({}))) as T | ApiError;
  if (!res.ok) {
    const err = (data as ApiError).error ?? res.statusText;
    throw new Error(typeof err === "string" ? err : String(err));
  }
  return data as T;
}

export async function apiFetch<T>(
  path: string,
  options: RequestInit = {}
): Promise<T> {
  const base = getApiBaseUrl();
  const token = typeof window !== "undefined" ? getToken() : null;
  const headers: HeadersInit = {
    "Content-Type": "application/json",
    ...(options.headers as Record<string, string>),
  };
  if (token) (headers as Record<string, string>)["Authorization"] = `Bearer ${token}`;
  const res = await fetch(`${base}${path.startsWith("/") ? path : `/${path}`}`, {
    ...options,
    headers: { ...headers, ...(options.headers as object) },
  });
  if (res.status === 401) {
    redirectToLoginOn401();
  }
  return handleResponse<T>(res);
}

export interface RegisterReq {
  username: string;
  email: string;
  password: string;
}

export interface RegisterRes {
  id: number;
}

export async function register(body: RegisterReq): Promise<RegisterRes> {
  return apiFetch<RegisterRes>("/api/v1/auth/register", {
    method: "POST",
    body: JSON.stringify(body),
  });
}

export interface LoginReq {
  username?: string;
  email?: string;
  password: string;
}

export interface LoginRes {
  token: string;
}

export async function login(body: LoginReq): Promise<LoginRes> {
  return apiFetch<LoginRes>("/api/v1/auth/login", {
    method: "POST",
    body: JSON.stringify(body),
  });
}

export async function logout(): Promise<void> {
  const token = getToken();
  if (token) {
    try {
      await apiFetch("/api/v1/auth/logout", { method: "POST" });
    } finally {
      clearToken();
    }
  } else {
    clearToken();
  }
}

export interface MeRes {
  user_id: number;
}

export async function me(): Promise<MeRes> {
  return apiFetch<MeRes>("/api/v1/me");
}

export interface UploadRes {
  pdf_id: string;
  job_id: string;
}

export async function uploadPdf(file: File): Promise<UploadRes> {
  const base = getApiBaseUrl();
  const token = getToken();
  if (!token) throw new Error("unauthorized");
  const form = new FormData();
  form.append("file", file);
  const res = await fetch(`${base}/api/v1/pdfs/upload`, {
    method: "POST",
    headers: { Authorization: `Bearer ${token}` },
    body: form,
  });
  if (res.status === 401) {
    redirectToLoginOn401();
  }
  const data = (await res.json().catch(() => ({}))) as UploadRes | ApiError;
  if (!res.ok) {
    const err = (data as ApiError).error ?? res.statusText;
    throw new Error(typeof err === "string" ? err : String(err));
  }
  return data as UploadRes;
}

export interface ListPDFItem {
  id: number;
  filename: string;
  total_pages: number;
  status: string;
  created_at: string;
}

export interface ListPDFsRes {
  pdfs: ListPDFItem[];
}

export async function listPdfs(): Promise<ListPDFsRes> {
  return apiFetch<ListPDFsRes>("/api/v1/pdfs");
}

export interface PDFDetailRes {
  id: number;
  filename: string;
  total_pages: number;
  image_urls: string[];
  text_urls: string[];
}

export async function getPdfDetail(id: number): Promise<PDFDetailRes> {
  return apiFetch<PDFDetailRes>(`/api/v1/pdfs/${id}`);
}

export function getJobEventsUrl(jobId: string): string {
  const base = getApiBaseUrl();
  return `${base}/api/v1/jobs/${jobId}/events`;
}

export interface PageEvent {
  page: number;
  image_url: string;
  text: string;
}

export type JobEventType = "page" | "end";

export interface JobEventCallback {
  onPage?: (data: PageEvent) => void;
  onEnd?: () => void;
  onError?: (err: Error) => void;
}

export async function subscribeJobEvents(
  jobId: string,
  callbacks: JobEventCallback
): Promise<() => void> {
  const token = getToken();
  if (!token) {
    callbacks.onError?.(new Error("unauthorized"));
    return () => {};
  }
  const url = getJobEventsUrl(jobId);
  const controller = new AbortController();
  const abort = () => controller.abort();

  fetch(url, {
    headers: { Authorization: `Bearer ${token}` },
    signal: controller.signal,
  })
    .then(async (res) => {
      if (!res.ok) {
        if (res.status === 401) {
          redirectToLoginOn401();
        }
        const text = await res.text();
        callbacks.onError?.(new Error(text || res.statusText));
        return;
      }
      const reader = res.body?.getReader();
      if (!reader) {
        callbacks.onError?.(new Error("no body"));
        return;
      }
      const decoder = new TextDecoder();
      let buffer = "";
      let currentEvent = "";
      try {
        while (true) {
          const { done, value } = await reader.read();
          if (done) break;
          buffer += decoder.decode(value, { stream: true });
          const lines = buffer.split("\n");
          buffer = lines.pop() ?? "";
          for (const line of lines) {
            if (line.startsWith("event:")) {
              currentEvent = line.slice(6).trim();
            } else if (line.startsWith("data:") && currentEvent) {
              const data = line.slice(5).trim();
              if (currentEvent === "page" && data && data !== "{}") {
                try {
                  const payload = JSON.parse(data) as PageEvent;
                  callbacks.onPage?.(payload);
                } catch {
                  // ignore
                }
              } else if (currentEvent === "end") {
                callbacks.onEnd?.();
                return;
              }
              currentEvent = "";
            }
          }
        }
        callbacks.onEnd?.();
      } catch (err) {
        if ((err as Error).name !== "AbortError") {
          callbacks.onError?.(err instanceof Error ? err : new Error(String(err)));
        }
      }
    })
    .catch((err) => {
      if ((err as Error).name !== "AbortError") {
        callbacks.onError?.(err instanceof Error ? err : new Error(String(err)));
      }
    });

  return abort;
}

export interface ChatStreamCallbacks {
  onChunk?: (content: string) => void;
  onDone?: () => void;
  onError?: (err: Error) => void;
}

export function sendChatMessage(
  message: string,
  callbacks: ChatStreamCallbacks
): () => void {
  const token = getToken();
  if (!token) {
    callbacks.onError?.(new Error("unauthorized"));
    return () => {};
  }
  const base = getApiBaseUrl();
  const controller = new AbortController();
  const abort = () => controller.abort();

  fetch(`${base}/api/v1/chat`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      Authorization: `Bearer ${token}`,
    },
    body: JSON.stringify({ message }),
    signal: controller.signal,
  })
    .then(async (res) => {
      if (res.status === 401) {
        redirectToLoginOn401();
        return;
      }
      if (!res.ok) {
        const text = await res.text();
        callbacks.onError?.(new Error(text || res.statusText));
        return;
      }
      const reader = res.body?.getReader();
      if (!reader) {
        callbacks.onError?.(new Error("no body"));
        return;
      }
      const decoder = new TextDecoder();
      let buffer = "";
      let currentEvent = "";
      try {
        while (true) {
          const { done, value } = await reader.read();
          if (done) break;
          buffer += decoder.decode(value, { stream: true });
          const lines = buffer.split("\n");
          buffer = lines.pop() ?? "";
          for (const line of lines) {
            if (line.startsWith("event:")) {
              currentEvent = line.slice(6).trim();
            } else if (line.startsWith("data:") && currentEvent) {
              const data = line.slice(5).trim();
              if (currentEvent === "done") {
                callbacks.onDone?.();
                return;
              }
              if (data && data !== "{}") {
                try {
                  const payload = JSON.parse(data) as { content?: string; error?: string };
                  if (currentEvent === "chunk" && payload.content !== undefined) {
                    callbacks.onChunk?.(payload.content);
                  } else if (currentEvent === "error" && payload.error) {
                    callbacks.onError?.(new Error(payload.error));
                    return;
                  }
                } catch {
                  // ignore parse
                }
              }
              currentEvent = "";
            }
          }
        }
        callbacks.onDone?.();
      } catch (err) {
        if ((err as Error).name !== "AbortError") {
          callbacks.onError?.(err instanceof Error ? err : new Error(String(err)));
        }
      }
    })
    .catch((err) => {
      if ((err as Error).name !== "AbortError") {
        callbacks.onError?.(err instanceof Error ? err : new Error(String(err)));
      }
    });

  return abort;
}
