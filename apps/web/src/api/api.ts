import { config } from "../config";

const DEFAULT_TIMEOUT = 10_000;
export type ApiCallOptions = RequestInit & { timeout?: number };

export class ApiError extends Error {
  readonly status: number;
  readonly errMessage: string;

  constructor(status: number, response: string) {
    super();
    this.status = status;
    this.errMessage = response;
  }
}

export async function apiCall(url: string, { timeout = DEFAULT_TIMEOUT, signal, ...rest }: ApiCallOptions = {}) {
  const timeSignal = AbortSignal.timeout(timeout);
  const res = await fetch(config.apiBaseUrl + url, {
    ...rest,
    signal: signal ? AbortSignal.any([signal, timeSignal]) : timeSignal
  });

  if (!res.ok) {
    throw new ApiError(res.status, (await res.json()).error);
  }
  
  return res;
}

