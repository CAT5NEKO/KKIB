import { signProof } from "./deviceKey";

export class ApiError extends Error {
  code: string;
  status: number;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
  }
}

type RequestOptions = {
  method?: string;
  body?: unknown;
  authenticated?: boolean;
};

export async function apiFetch<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const method = options.method ?? "GET";
  const headers = new Headers();
  const authenticated = options.authenticated ?? true;
  if (options.body !== undefined) {
    headers.set("Content-Type", "application/json");
  }
  if (authenticated) {
    const signedURL = new URL(path, window.location.origin);
    headers.set("DPoP", await signProof(method, signedURL.pathname));
  }
  const response = await fetch(path, {
    method,
    headers,
    credentials: "same-origin",
    body: options.body === undefined ? undefined : JSON.stringify(options.body),
  });
  if (response.status === 204) {
    return undefined as T;
  }
  const text = await response.text();
  let payload: unknown;
  if (text) {
    try {
      payload = JSON.parse(text) as unknown;
    } catch {
      if (!response.ok) {
        throw new ApiError(response.status, "request_failed", "リクエストに失敗しました");
      }
      throw new ApiError(response.status, "invalid_response", "応答を解釈できません");
    }
  }
  if (!response.ok) {
    if (response.status === 401 && authenticated) {
      window.dispatchEvent(new Event("kkib:unauthorized"));
    }
    const errorPayload = payload as { error?: { code?: string; message?: string } } | undefined;
    throw new ApiError(
      response.status,
      errorPayload?.error?.code ?? "request_failed",
      errorPayload?.error?.message ?? "リクエストに失敗しました",
    );
  }
  return payload as T;
}
