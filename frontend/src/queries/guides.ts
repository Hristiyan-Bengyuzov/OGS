import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import type { Guide, GuideRequest, ID, SectionRequest } from '@/api/types'
import { guideService } from '@/services/guideService'
import { keys } from './keys'

// Every fetch counts as a view, so the guide is not refetched on focus.
export const useGuide = (id: ID) =>
  useQuery({
    queryKey: keys.guide(id),
    queryFn: () => guideService.get(id),
    enabled: Number.isFinite(id),
    refetchOnWindowFocus: false,
    staleTime: Infinity,
  })

export const useCreateGuide = (gameId: ID) => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (body: GuideRequest) => guideService.create(gameId, body),
    onSuccess: (guide) => {
      queryClient.setQueryData(keys.guide(guide.id), guide)
      return queryClient.invalidateQueries({ queryKey: ['guides', gameId] })
    },
  })
}

// Edits re-read the guide once afterwards. That read also counts as a view, which the server allows.
export const useGuideEditor = (guide: Guide) => {
  const queryClient = useQueryClient()
  const refresh = () =>
    Promise.all([
      queryClient.invalidateQueries({ queryKey: keys.guide(guide.id) }),
      queryClient.invalidateQueries({ queryKey: ['guides', guide.gameId] }),
    ])
  const id = guide.id
  return {
    update: useMutation({ mutationFn: (body: GuideRequest) => guideService.update(id, body), onSuccess: refresh }),
    remove: useMutation({
      mutationFn: () => guideService.remove(id),
      onSuccess: () => queryClient.invalidateQueries({ queryKey: ['guides', guide.gameId] }),
    }),
    addSection: useMutation({ mutationFn: (body: SectionRequest) => guideService.addSection(id, body), onSuccess: refresh }),
    updateSection: useMutation({
      mutationFn: ({ sectionId, ...body }: SectionRequest & { sectionId: ID; position: number }) =>
        guideService.updateSection(id, sectionId, body),
      onSuccess: refresh,
    }),
    removeSection: useMutation({ mutationFn: (sectionId: ID) => guideService.removeSection(id, sectionId), onSuccess: refresh }),
    uploadImage: useMutation({
      mutationFn: ({ sectionId, file }: { sectionId: ID; file: File }) => guideService.uploadImage(id, sectionId, file),
      onSuccess: refresh,
    }),
    removeImage: useMutation({
      mutationFn: ({ sectionId, imageId }: { sectionId: ID; imageId: ID }) => guideService.removeImage(id, sectionId, imageId),
      onSuccess: refresh,
    }),
  }
}

// Votes come back with the new counts, so the cached guide is patched instead of re-read.
export const useGuideVote = (guideId: ID) => {
  const queryClient = useQueryClient()
  const patch = (votes: { helpfulVotes: number; notHelpfulVotes: number; myVote?: boolean }) =>
    queryClient.setQueryData<Guide>(keys.guide(guideId), (g) => g && { ...g, ...votes })
  return useMutation({
    mutationFn: async (helpful: boolean | null) => {
      if (helpful !== null) return guideService.vote(guideId, helpful)
      await guideService.clearVote(guideId)
      return null
    },
    onSuccess: (votes, helpful) => {
      if (votes) return patch(votes)
      const g = queryClient.getQueryData<Guide>(keys.guide(guideId))
      if (!g) return
      patch({
        helpfulVotes: g.helpfulVotes - (g.myVote === true ? 1 : 0),
        notHelpfulVotes: g.notHelpfulVotes - (g.myVote === false ? 1 : 0),
        myVote: helpful ?? undefined,
      })
    },
  })
}
