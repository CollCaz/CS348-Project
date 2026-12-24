export type ApiError = {
  code: string;
  message: string;
  fields?: Record<string, string>;
};

export class ApiRequestError extends Error {
  constructor(
    message: string,
    readonly status: number,
    readonly code: string,
    readonly fields?: Record<string, string>,
  ) {
    super(message);
  }
}

type ErrorResponse = {
  error?: {
    code?: unknown;
    message?: unknown;
    fields?: unknown;
  };
};

export async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(path, {
    ...init,
    credentials: "same-origin",
    headers: {
      Accept: "application/json",
      ...init?.headers,
    },
  });

  if (!response.ok) {
    let error: ErrorResponse = {};
    try {
      error = (await response.json()) as ErrorResponse;
    } catch {
      // Use a safe message when the server response is missing or invalid.
    }

    const fields =
      error.error?.fields &&
      typeof error.error.fields === "object" &&
      !Array.isArray(error.error.fields)
        ? (error.error.fields as Record<string, string>)
        : undefined;

    throw new ApiRequestError(
      typeof error.error?.message === "string"
        ? error.error.message
        : "تعذّر إكمال الطلب. حاول مرة أخرى.",
      response.status,
      typeof error.error?.code === "string" ? error.error.code : "request_failed",
      fields,
    );
  }

  if (response.status === 204) return undefined as T;
  return (await response.json()) as T;
}

export type Health = { status: "ok" };

export function getHealth(signal?: AbortSignal) {
  return request<Health>("/api/health", { signal });
}
