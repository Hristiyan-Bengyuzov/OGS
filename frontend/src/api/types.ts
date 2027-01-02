// Shapes of the OGS REST API (backend/docs/swagger). Money is in minor units (cents).

export type ID = number

export interface Page<T> {
  items: T[]
  total: number
  limit: number
  offset: number
}

export interface ListParams {
  limit?: number
  offset?: number
  orderBy?: string
  order?: 'asc' | 'desc'
}

export interface ApiErrorBody {
  error: string
  fields?: Record<string, string>
}

// Users and auth

export type Role = 'customer' | 'administrator'

export interface User {
  id: ID
  email: string
  firstName: string
  lastName: string
  role: Role
  createdAt: string
  updatedAt: string
}

export interface LoginRequest {
  email: string
  password: string
}

export interface LoginResponse {
  accessToken: string
  tokenType: string
  expiresAt: string
  user: User
}

export interface RegisterRequest {
  email: string
  firstName: string
  lastName: string
  password: string
}

export interface CreateUserRequest extends RegisterRequest {
  role: Role
}

export interface UpdateUserRequest {
  email: string
  firstName: string
  lastName: string
  password?: string
  role?: Role
}

export interface UserFilters extends ListParams {
  email?: string
  firstName?: string
  lastName?: string
  role?: Role
}

// Catalog

export interface Genre {
  id: ID
  name: string
  createdAt: string
  updatedAt: string
}

export interface Publisher {
  id: ID
  name: string
  description: string
  website: string
  logoUrl: string
  createdAt: string
  updatedAt: string
}

export interface PublisherRequest {
  name: string
  description?: string
  website?: string
  logoUrl?: string
}

export interface GameFile {
  fileName: string
  contentType: string
  size: number
  checksum: string
  updatedAt: string
}

export interface Game {
  id: ID
  title: string
  description: string
  price: number
  // Over the reviews that are not hidden; null while there is nothing to average.
  averageRating: number | null
  averageSentiment: number | null
  reviewCount: number
  currency: string
  ageRating: string
  releaseDate: string
  coverUrl: string
  publisher: { id: ID; name: string }
  genres: { id: ID; name: string }[]
  file?: GameFile
  createdAt: string
  updatedAt: string
}

export interface GameRequest {
  title: string
  description?: string
  price: number
  currency?: string
  ageRating?: string
  releaseDate: string
  publisherId: ID
  genreIds?: ID[]
}

export type GameSort = 'title' | 'price' | 'rating' | 'releaseDate' | 'createdAt'

export interface GameFilters extends ListParams {
  search?: string
  publisherId?: ID
  genreId?: ID
  minPrice?: number
  maxPrice?: number
  orderBy?: GameSort
}

export interface GenreSuggestion {
  genreId: ID
  name: string
  probability: number
  suggested: boolean
  assigned: boolean
}

export interface GenreSuggestions {
  gameId: ID
  available: boolean
  threshold: number
  suggestions: GenreSuggestion[]
}

// Reviews and moderation

export type ReviewStatus = 'published' | 'flagged' | 'hidden'
export type DecisionSource = 'policy' | 'ai' | 'admin'

export interface Review {
  id: ID
  gameId: ID
  author: { id: ID; name: string }
  rating: number
  text: string
  status: ReviewStatus
  createdAt: string
  updatedAt: string
}

export interface ReviewPage extends Page<Review> {
  // null while the game has no rated (or no sentiment-checked) reviews
  averageRating: number | null
  averageSentiment: number | null
  // The viewer's own review, which may be on another page
  myReview: Review | null
}

export interface ReviewRequest {
  rating: number
  text: string
}

export interface ModerationReview extends Omit<Review, 'gameId'> {
  game: { id: ID; title: string }
  // null when Jev could not check the review
  abuseProbability: number | null
  sentimentScore: number | null
  decisionSource: DecisionSource
  outcome: 'auto' | 'escalated' | null
  moderatedAt?: string | null
  moderatedById?: ID | null
}

export interface ModerationFilters extends ListParams {
  status?: ReviewStatus
  decisionSource?: DecisionSource
}

// Guides

export const guideCategories = [
  'walkthrough',
  'basics',
  'achievements',
  'characters',
  'maps',
  'secrets',
  'multiplayer',
  'technical',
  'other',
] as const

export type GuideCategory = (typeof guideCategories)[number]

export interface GuideSummary {
  id: ID
  gameId: ID
  title: string
  category: GuideCategory
  author: { id: ID; name: string }
  viewCount: number
  helpfulVotes: number
  notHelpfulVotes: number
  createdAt: string
  updatedAt: string
}

export interface GuideImage {
  id: ID
  url: string
  position: number
  contentType: string
  size: number
  createdAt: string
  updatedAt: string
}

export interface GuideSection {
  id: ID
  title: string
  body: string
  position: number
  images: GuideImage[]
  createdAt: string
  updatedAt: string
}

export interface Guide extends GuideSummary {
  sections: GuideSection[]
  // true helpful, false not helpful, absent when the caller has not voted
  myVote?: boolean
}

export interface GuideRequest {
  title: string
  category: GuideCategory
}

export interface SectionRequest {
  title: string
  body?: string
  position?: number
}

export interface GuideVotes {
  guideId: ID
  helpfulVotes: number
  notHelpfulVotes: number
  myVote?: boolean
}

export interface GuideFilters extends ListParams {
  category?: GuideCategory
  orderBy?: 'createdAt' | 'helpfulness' | 'viewCount' | 'title'
}

// Orders, library, receipts, refunds

export type OrderStatus = 'pending' | 'paid' | 'cancelled'

export interface OrderItem {
  id: ID
  gameId: ID
  gameTitle: string
  price: number
}

export interface Order {
  id: ID
  userId: ID
  status: OrderStatus
  currency: string
  totalAmount: number
  items: OrderItem[]
  receiptIds: ID[]
  paidAt?: string
  createdAt: string
  updatedAt: string
}

export interface CheckoutResponse {
  // Absent for a free order, which is paid at once.
  checkoutUrl?: string
  order: Order
}

export interface OrderFilters extends ListParams {
  userId?: ID
  status?: OrderStatus
}

export interface LibraryEntry {
  id: ID
  acquiredAt: string
  downloadCount: number
  game: {
    id: ID
    title: string
    coverUrl: string
    inCatalog: boolean
    publisher: { id: ID; name: string }
    file?: { fileName: string; size: number; checksum: string }
  }
}

export interface ReceiptItem {
  orderItemId: ID
  gameTitle: string
  publisherName: string
  amount: number
}

export interface Receipt {
  id: ID
  number: string
  kind: 'purchase' | 'refund'
  userId: ID
  orderId: ID
  refundRequestId?: ID
  issuedAt: string
  billingName: string
  billingEmail: string
  billingCountry: string | null
  paymentMethod: string
  cardBrand: string | null
  cardLast4: string | null
  currency: string
  subtotal: number
  // Basis points: 2000 is 20%.
  taxRate: number
  taxAmount: number
  total: number
  items: ReceiptItem[]
}

export interface ReceiptFilters extends ListParams {
  userId?: ID
  orderId?: ID
  kind?: Receipt['kind']
  from?: string
  to?: string
}

export type RefundReason = 'technical_problem' | 'not_as_described' | 'accidental_purchase' | 'other'
export type RefundStatus = 'pending' | 'approved' | 'rejected'

export interface Refund {
  id: ID
  userId: ID
  orderId: ID
  orderItemId: ID
  game: { id: ID; title: string }
  reason: RefundReason
  description: string
  status: RefundStatus
  amount: number
  currency: string
  decisionSource?: DecisionSource | null
  decidedAt?: string | null
  decidedById?: ID | null
  // Administrators only. The values are null when Jev did not check the request.
  analysis?: {
    abuseProbability: number | null
    reasonCategory: RefundReason | null
    reasonProbability: number | null
    outcome: 'auto' | 'escalated' | null
  } | null
  // Administrators only, and only on a single refund, not in the list.
  customer?: {
    paidAt: string | null
    downloadCount: number
    approvedRefunds: number
    pendingRefunds: number
    rejectedRefunds: number
  } | null
  createdAt: string
  updatedAt: string
}

export interface RefundRequest {
  orderItemId: ID
  reason: RefundReason
  description: string
}

export interface RefundFilters extends ListParams {
  userId?: ID
  status?: RefundStatus
}

// Admin dashboard (SSE)

export interface DashboardStats {
  reviews: {
    checked: number
    automatic: number
    automaticShare: number | null
    awaitingModeration: number
    changedByAdministrator: number
    changedShare: number | null
  }
  refunds: {
    requests: number
    automatic: number
    automaticShare: number | null
    pending: number
  }
}

export type DashboardEvent =
  | { type: 'stats'; data: DashboardStats }
  | { type: 'review.queued' | 'review.moderated'; data: ModerationReview }
  | { type: 'refund.requested' | 'refund.decided'; data: Refund }
