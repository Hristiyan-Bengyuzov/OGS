import { useMutation, useQueryClient } from '@tanstack/react-query'
import type { ID, ReviewRequest } from '@/api/types'
import { reviewService } from '@/services/reviewService'

export function useReviewMutations(gameId: ID) {
  const queryClient = useQueryClient()
  const refresh = () => queryClient.invalidateQueries({ queryKey: ['reviews', gameId] })

  return {
    create: useMutation({ mutationFn: (body: ReviewRequest) => reviewService.create(gameId, body), onSuccess: refresh }),
    update: useMutation({
      mutationFn: ({ id, ...body }: ReviewRequest & { id: ID }) => reviewService.update(id, body),
      onSuccess: refresh,
    }),
    remove: useMutation({ mutationFn: (id: ID) => reviewService.remove(id), onSuccess: refresh }),
  }
}
