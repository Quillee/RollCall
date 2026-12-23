// Shared shape of the JSON the Go backend (`server/`) returns, consumed by
// the frontend (`apps/web`). Keep this in sync with the Go structs in
// `server/internal/domain` — there is no codegen wiring it up yet.

export type HealthResponse = {
  status: "ok"
}

/** Mirrors BGG's wishlistpriority collection field. 5 = "Don't buy this". */
export type WishlistPriority = 1 | 2 | 3 | 4 | 5

export type PriceOffer = {
  store: string
  price: number
  currency: string
  inStock: boolean
  url: string
}

export type WishlistItem = {
  bggId: number
  name: string
  wishlistPriority: WishlistPriority
  offers: PriceOffer[]
  bestOffer: PriceOffer | null
}

export type WishlistPricesResponse = {
  username: string
  items: WishlistItem[]
}

/** A board game the app knows about, owned or not. Null means unknown. */
export type Game = {
  publicId: string
  bggId: number | null
  name: string
  yearPublished: number | null
  imageUrl: string | null
  thumbnailUrl: string | null
  minPlayers: number | null
  maxPlayers: number | null
  minPlayingTimeMinutes: number | null
  maxPlayingTimeMinutes: number | null
  /** BGG average weight, 1 to 5. */
  weight: number | null
  description: string | null
  /** ISO-8601 UTC, like the other timestamps. */
  bggSyncedAt: string | null
  createdAt: string
  updatedAt: string
}
