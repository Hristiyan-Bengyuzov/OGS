// One place for query keys, so mutations can invalidate exactly what they change.
export const keys = {
  games: (filters?: object) => ['games', filters ?? {}] as const,
  game: (id: number) => ['game', id] as const,
  genres: () => ['genres'] as const,
  publishers: (filters?: object) => ['publishers', filters ?? {}] as const,
  publisher: (id: number) => ['publisher', id] as const,
  publisherGames: (id: number, filters?: object) => ['publisher', id, 'games', filters ?? {}] as const,
  reviews: (gameId: number, filters?: object) => ['reviews', gameId, filters ?? {}] as const,
  guides: (gameId: number, filters?: object) => ['guides', gameId, filters ?? {}] as const,
  guide: (id: number) => ['guide', id] as const,
  library: (filters?: object) => ['library', filters ?? {}] as const,
  orders: (filters?: object) => ['orders', filters ?? {}] as const,
  receipts: (filters?: object) => ['receipts', filters ?? {}] as const,
  receipt: (id: number) => ['receipt', id] as const,
  refunds: (filters?: object) => ['refunds', filters ?? {}] as const,
  user: (id: number) => ['user', id] as const,
}
