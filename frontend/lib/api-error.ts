import type { ErrorResponse } from "@/types/api";

export class ApiError extends Error {
  readonly status: number;

  constructor(message: string, status: number) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

export async function parseApiError(response: Response): Promise<string> {
  try {
    const body = (await response.json()) as ErrorResponse;
    if (body.error) return body.error;
  } catch {
    // ignore JSON parse failures
  }
  return response.statusText || "Request failed";
}
