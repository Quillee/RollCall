import type { HealthResponse } from "@rollc/api-contract"
import { apiCall } from "./api"

export default async function fetchHealth(): Promise<HealthResponse> {
  return (await apiCall("/api/health")).json();
}
