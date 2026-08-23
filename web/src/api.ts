import type { RunPatch, WizardResponse, WizardRun } from "./types";

export class ApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
  ) {
    super(message);
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(path, {
    ...init,
    headers: {
      Accept: "application/json",
      ...(init?.body ? { "Content-Type": "application/json" } : {}),
      ...init?.headers,
    },
  });

  if (!response.ok) {
    let message = `リクエストに失敗しました (${response.status})`;
    try {
      const body = (await response.json()) as { error?: string };
      if (body.error) message = body.error;
    } catch {
      // Keep the HTTP status fallback when an error body is not JSON.
    }
    throw new ApiError(message, response.status);
  }

  return (await response.json()) as T;
}

export function getWizard(): Promise<WizardResponse> {
  return request<WizardResponse>("/api/wizard");
}

export function createRun(): Promise<WizardRun> {
  return request<WizardRun>("/api/runs", { method: "POST" });
}

export function getRun(id: string): Promise<WizardRun> {
  return request<WizardRun>(`/api/runs/${encodeURIComponent(id)}`);
}

export function patchRun(id: string, patch: RunPatch): Promise<WizardRun> {
  return request<WizardRun>(`/api/runs/${encodeURIComponent(id)}`, {
    method: "PATCH",
    body: JSON.stringify(patch),
  });
}
