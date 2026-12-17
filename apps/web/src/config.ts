type Config = { readonly apiBaseUrl: string }

export const config: Config = Object.freeze({
  apiBaseUrl: (import.meta.env.VITE_API_BASE_URL ?? "").replace(/\/+$/, ""),
})
