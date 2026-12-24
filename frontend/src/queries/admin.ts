import { keepPreviousData, useMutation, useQuery, useQueryClient, type QueryClient } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import type {
  CreateUserRequest,
  DashboardEvent,
  DashboardStats,
  Game,
  GameRequest,
  ID,
  ModerationFilters,
  PublisherRequest,
  RefundFilters,
  UpdateUserRequest,
  UserFilters,
} from '@/api/types'
import { useAuth } from '@/lib/auth'
import { subscribeDashboard } from '@/services/dashboardService'
import { gameService } from '@/services/gameService'
import { genreService } from '@/services/genreService'
import { publisherService } from '@/services/publisherService'
import { refundService } from '@/services/refundService'
import { moderationService, reviewService } from '@/services/reviewService'
import { userService } from '@/services/userService'
import { keys } from './keys'

const invalidate = (queryClient: QueryClient, ...names: string[]) =>
  Promise.all(names.map((name) => queryClient.invalidateQueries({ queryKey: [name] })))

// Catalog

export function useGameMutations() {
  const queryClient = useQueryClient()
  // Every answer is the whole game, so the open editor is patched instead of re-read.
  const onSuccess = (game: Game) => {
    queryClient.setQueryData(keys.game(game.id), game)
    return invalidate(queryClient, 'games', 'publisher')
  }
  return {
    create: useMutation({ mutationFn: (body: GameRequest) => gameService.create(body), onSuccess }),
    update: useMutation({
      mutationFn: ({ id, body }: { id: ID; body: GameRequest }) => gameService.update(id, body),
      onSuccess,
    }),
    remove: useMutation({
      mutationFn: (id: ID) => gameService.remove(id),
      onSuccess: () => invalidate(queryClient, 'games', 'publisher'),
    }),
    uploadCover: useMutation({
      mutationFn: ({ id, file }: { id: ID; file: File }) => gameService.uploadCover(id, file),
      onSuccess,
    }),
    uploadFile: useMutation({
      mutationFn: ({ id, file, onProgress }: { id: ID; file: File; onProgress: (share: number) => void }) =>
        gameService.uploadFile(id, file, (e) => onProgress(e.progress ?? 0)),
      onSuccess,
    }),
  }
}

export const useSuggestGenres = () => useMutation({ mutationFn: (gameId: ID) => gameService.suggestGenres(gameId) })

export function useGenreMutations() {
  const queryClient = useQueryClient()
  // Games show their genre names.
  const onSuccess = () => invalidate(queryClient, 'genres', 'games', 'game')
  return {
    create: useMutation({ mutationFn: (name: string) => genreService.create(name), onSuccess }),
    update: useMutation({ mutationFn: ({ id, name }: { id: ID; name: string }) => genreService.update(id, name), onSuccess }),
    remove: useMutation({ mutationFn: (id: ID) => genreService.remove(id), onSuccess }),
  }
}

export function usePublisherMutations() {
  const queryClient = useQueryClient()
  const onSuccess = () => invalidate(queryClient, 'publishers', 'publisher', 'games', 'game')
  return {
    create: useMutation({ mutationFn: (body: PublisherRequest) => publisherService.create(body), onSuccess }),
    update: useMutation({
      mutationFn: ({ id, body }: { id: ID; body: PublisherRequest }) => publisherService.update(id, body),
      onSuccess,
    }),
    remove: useMutation({ mutationFn: (id: ID) => publisherService.remove(id), onSuccess }),
  }
}

// Users

export const useUsers = (filters?: UserFilters) =>
  useQuery({ queryKey: keys.users(filters), queryFn: () => userService.list(filters), placeholderData: keepPreviousData })

export const useUser = (id: ID) =>
  useQuery({ queryKey: keys.user(id), queryFn: () => userService.get(id), staleTime: 5 * 60_000 })

export function useUserMutations() {
  const queryClient = useQueryClient()
  const { user: me, setUser, logout } = useAuth()
  return {
    create: useMutation({
      mutationFn: (body: CreateUserRequest) => userService.create(body),
      onSuccess: () => invalidate(queryClient, 'users'),
    }),
    update: useMutation({
      mutationFn: ({ id, body }: { id: ID; body: UpdateUserRequest }) => userService.update(id, body),
      onSuccess: (updated) => {
        if (updated.id === me?.id) setUser(updated)
        return invalidate(queryClient, 'users', 'user')
      },
    }),
    remove: useMutation({
      mutationFn: (id: ID) => userService.remove(id),
      onSuccess: (_, id) => (id === me?.id ? logout() : invalidate(queryClient, 'users', 'user')),
    }),
  }
}

// Moderation

export const useModerationQueue = (filters?: ModerationFilters) =>
  useQuery({
    queryKey: keys.moderation(filters),
    queryFn: () => moderationService.list(filters),
    placeholderData: keepPreviousData,
  })

export function useModerationMutations() {
  const queryClient = useQueryClient()
  // A decision shows or hides the review on its game, which also moves the average rating.
  const onSuccess = () => invalidate(queryClient, 'moderation', 'reviews', 'games', 'game')
  return {
    decide: useMutation({
      mutationFn: ({ id, decision }: { id: ID; decision: 'approve' | 'hide' }) => moderationService.decide(id, decision),
      onSuccess,
    }),
    remove: useMutation({ mutationFn: (id: ID) => reviewService.remove(id), onSuccess }),
  }
}

// Refunds

export const useRefundQueue = (filters?: RefundFilters) =>
  useQuery({ queryKey: keys.refunds(filters), queryFn: () => refundService.list(filters), placeholderData: keepPreviousData })

// Only a single refund carries the customer's downloads and refund history.
export const useRefund = (id: ID) => useQuery({ queryKey: keys.refund(id), queryFn: () => refundService.get(id) })

export function useDecideRefund() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, decision }: { id: ID; decision: 'approve' | 'reject' }) => refundService.decide(id, decision),
    onSuccess: () => invalidate(queryClient, 'refunds', 'refund', 'orders', 'receipts'),
  })
}

// Dashboard

const RECONNECT_MS = 3000
const ACTIVITY = 8

export type DashboardActivity = Exclude<DashboardEvent, { type: 'stats' }> & { key: number; at: Date }

// The stream sends the statistics itself; for the queues it only says that something changed, so they are read again.
// Events are not stored on the server, so the queues are also read again after every reconnect.
export function useDashboardStream() {
  const queryClient = useQueryClient()
  const [stats, setStats] = useState<DashboardStats>()
  const [activity, setActivity] = useState<DashboardActivity[]>([])
  const [live, setLive] = useState(false)

  useEffect(() => {
    let key = 0
    let dropped = false
    let timer: ReturnType<typeof setTimeout> | undefined
    let close = () => {}

    const onEvent = (event: DashboardEvent) => {
      if (event.type === 'stats') {
        setStats(event.data)
        setLive(true)
        if (dropped) void invalidate(queryClient, 'moderation', 'refunds', 'refund')
        dropped = false
        return
      }
      setActivity((prev) => [{ ...event, key: ++key, at: new Date() }, ...prev].slice(0, ACTIVITY))
      if (event.type.startsWith('review.')) void invalidate(queryClient, 'moderation')
      else void invalidate(queryClient, 'refunds', 'refund')
    }
    const connect = () => {
      close = subscribeDashboard(onEvent, () => {
        setLive(false)
        dropped = true
        timer = setTimeout(connect, RECONNECT_MS)
      })
    }

    connect()
    return () => {
      clearTimeout(timer)
      close()
    }
  }, [queryClient])

  return { stats, activity, live }
}
