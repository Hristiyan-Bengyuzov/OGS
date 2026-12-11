import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import type { ID, ListParams, UpdateUserRequest } from '@/api/types'
import { useAuth } from '@/lib/auth'
import { libraryService } from '@/services/libraryService'
import { orderService } from '@/services/orderService'
import { userService } from '@/services/userService'
import { keys } from './keys'

export const useMe = () => {
  const { user } = useAuth()
  return useQuery({ queryKey: keys.user(user?.id ?? 0), queryFn: () => userService.get(user!.id), enabled: !!user })
}

export const useUpdateMe = () => {
  const { user, setUser } = useAuth()
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (body: UpdateUserRequest) => userService.update(user!.id, body),
    onSuccess: (updated) => {
      setUser(updated)
      queryClient.setQueryData(keys.user(updated.id), updated)
    },
  })
}

export const useDeleteMe = () => {
  const { user, logout } = useAuth()
  return useMutation({
    mutationFn: () => userService.remove(user!.id),
    onSuccess: () => logout(),
  })
}

// Owned game ids, so the catalog can show "In library" instead of a buy button.
export const useOwnedGameIds = () => {
  const { user } = useAuth()
  return useQuery({
    queryKey: keys.library({ owned: true }),
    queryFn: async () => new Set((await libraryService.list({ limit: 100 })).items.map((e) => e.game.id)),
    enabled: user?.role === 'customer',
    staleTime: 60_000,
  })
}

export const useCheckout = () =>
  useMutation({
    mutationFn: (gameIds: ID[]) => orderService.checkout(gameIds),
  })

export const useLibrary = (filters?: ListParams) => {
  const { user } = useAuth()
  return useQuery({ queryKey: keys.library(filters), queryFn: () => libraryService.list(filters), enabled: !!user })
}
