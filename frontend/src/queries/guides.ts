import { useMutation, useQuery, useQueryClient, type QueryClient } from '@tanstack/react-query'
import { ApiError } from '@/api/client'
import type { Guide, GuideRequest, ID } from '@/api/types'
import { guideDrafts } from '@/lib/guideDrafts'
import { parseVideo } from '@/lib/videos'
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

export const useRemoveGuide = (guide: Guide) => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: () => guideService.remove(guide.id),
    onSuccess: () => {
      guideDrafts.discard(guide.id)
      return queryClient.invalidateQueries({ queryKey: ['guides', guide.gameId] })
    },
  })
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

// The link of the video behind a share link, or nothing when there is none. Fails when that cannot be found out now.
export async function followShareLink(queryClient: QueryClient, link: string) {
  try {
    const url = await queryClient.fetchQuery({
      queryKey: keys.shareLink(link),
      queryFn: () => guideService.followShareLink(link),
      staleTime: Infinity,
    })
    return parseVideo(url)?.url
  } catch (e) {
    if (e instanceof ApiError && e.status === 404) return undefined
    throw e
  }
}

export function useFollowShareLink() {
  const queryClient = useQueryClient()
  return (link: string) => followShareLink(queryClient, link)
}
