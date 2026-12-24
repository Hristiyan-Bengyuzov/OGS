import { useMutation, useQueryClient } from '@tanstack/react-query'
import type { ID, ReviewRequest } from '@/api/types'
import { reviewService } from '@/services/reviewService'
import { keys } from './keys'

export function useReviewMutations(gameId: ID) {
  const queryClient = useQueryClient()
  // The game carries its average rating, so it changes with its reviews.
  const refresh = () =>
    Promise.all([
      queryClient.invalidateQueries({ queryKey: ['reviews', gameId] }),
      queryClient.invalidateQueries({ queryKey: keys.game(gameId) }),
      queryClient.invalidateQueries({ queryKey: ['games'] }),
    ])

  return {
    create: useMutation({ mutationFn: (body: ReviewRequest) => reviewService.create(gameId, body), onSuccess: refresh }),
    update: useMutation({
      mutationFn: ({ id, ...body }: ReviewRequest & { id: ID }) => reviewService.update(id, body),
      onSuccess: refresh,
    }),
    remove: useMutation({ mutationFn: (id: ID) => reviewService.remove(id), onSuccess: refresh }),
  }
}
