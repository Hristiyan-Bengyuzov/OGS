import { keepPreviousData, useQuery } from '@tanstack/react-query'
import type { GameFilters, GuideFilters, ID, ListParams } from '@/api/types'
import { gameService } from '@/services/gameService'
import { genreService } from '@/services/genreService'
import { guideService } from '@/services/guideService'
import { publisherService } from '@/services/publisherService'
import { reviewService } from '@/services/reviewService'
import { keys } from './keys'

export const useGames = (filters?: GameFilters) =>
  useQuery({ queryKey: keys.games(filters), queryFn: () => gameService.list(filters), placeholderData: keepPreviousData })

export const useGame = (id: ID) => useQuery({ queryKey: keys.game(id), queryFn: () => gameService.get(id) })

export const useGenres = () =>
  useQuery({ queryKey: keys.genres(), queryFn: () => genreService.list({ limit: 100 }), staleTime: 5 * 60_000 })

export const usePublishers = (filters?: ListParams) =>
  useQuery({
    queryKey: keys.publishers(filters),
    queryFn: () => publisherService.list(filters),
    placeholderData: keepPreviousData,
  })

export const usePublisher = (id: ID) =>
  useQuery({ queryKey: keys.publisher(id), queryFn: () => publisherService.get(id) })

export const usePublisherGames = (id: ID, filters?: ListParams) =>
  useQuery({
    queryKey: keys.publisherGames(id, filters),
    queryFn: () => publisherService.games(id, filters),
    placeholderData: keepPreviousData,
  })

export const useReviews = (gameId: ID, filters?: ListParams) =>
  useQuery({ queryKey: keys.reviews(gameId, filters), queryFn: () => reviewService.listForGame(gameId, filters) })

export const useGuides = (gameId: ID, filters?: GuideFilters) =>
  useQuery({ queryKey: keys.guides(gameId, filters), queryFn: () => guideService.listForGame(gameId, filters) })
