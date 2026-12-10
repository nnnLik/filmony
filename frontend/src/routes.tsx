import { lazy, Suspense } from 'react'
import { Route, Routes } from 'react-router'

import { RequireAuth } from './auth/RequireAuth'
import { AppShell } from './layout/AppShell'
import { RoutePageFallback } from './layout/RoutePageFallback'

const FeedPage = lazy(async () => {
  const m = await import('./pages/FeedPage')
  return { default: m.FeedPage }
})
const SearchPage = lazy(async () => {
  const m = await import('./pages/SearchPage')
  return { default: m.SearchPage }
})
const CreateCardPage = lazy(async () => {
  const m = await import('./pages/CreateCardPage')
  return { default: m.CreateCardPage }
})
const ProfilePage = lazy(async () => {
  const m = await import('./pages/ProfilePage')
  return { default: m.ProfilePage }
})
const ProfileEditPage = lazy(async () => {
  const m = await import('./pages/ProfileEditPage')
  return { default: m.ProfileEditPage }
})
const SubscriptionsPage = lazy(async () => {
  const m = await import('./pages/SubscriptionsPage')
  return { default: m.SubscriptionsPage }
})
const PublicProfilePage = lazy(async () => {
  const m = await import('./pages/PublicProfilePage')
  return { default: m.PublicProfilePage }
})
const FilmDetailPage = lazy(async () => {
  const m = await import('./pages/FilmDetailPage')
  return { default: m.FilmDetailPage }
})
const FilmWatchPage = lazy(async () => {
  const m = await import('./pages/FilmWatchPage')
  return { default: m.FilmWatchPage }
})
const WatchPartyRedirectPage = lazy(async () => {
  const m = await import('./pages/WatchPartyRedirectPage')
  return { default: m.WatchPartyRedirectPage }
})
const ActorDetailPage = lazy(async () => {
  const m = await import('./pages/ActorDetailPage')
  return { default: m.ActorDetailPage }
})
const DirectorDetailPage = lazy(async () => {
  const m = await import('./pages/DirectorDetailPage')
  return { default: m.DirectorDetailPage }
})
const DirectorsIndexPage = lazy(async () => {
  const m = await import('./pages/DirectorsIndexPage')
  return { default: m.DirectorsIndexPage }
})
const FranchiseDetailPage = lazy(async () => {
  const m = await import('./pages/FranchiseDetailPage')
  return { default: m.FranchiseDetailPage }
})
const GenresIndexPage = lazy(async () => {
  const m = await import('./pages/GenresIndexPage')
  return { default: m.GenresIndexPage }
})
const GenreDetailPage = lazy(async () => {
  const m = await import('./pages/GenreDetailPage')
  return { default: m.GenreDetailPage }
})
const CatalogDetailPage = lazy(async () => {
  const m = await import('./pages/CatalogDetailPage')
  return { default: m.CatalogDetailPage }
})
const FeedPostDetailPage = lazy(async () => {
  const m = await import('./pages/FeedPostDetailPage')
  return { default: m.FeedPostDetailPage }
})
const MovieCardDetailPage = lazy(async () => {
  const m = await import('./pages/MovieCardDetailPage')
  return { default: m.MovieCardDetailPage }
})
const ShareMovieCardPage = lazy(async () => {
  const m = await import('./pages/ShareMovieCardPage')
  return { default: m.ShareMovieCardPage }
})
const EditMovieCardPage = lazy(async () => {
  const m = await import('./pages/EditMovieCardPage')
  return { default: m.EditMovieCardPage }
})
const CreateWatchlistPage = lazy(async () => {
  const m = await import('./pages/CreateWatchlistPage')
  return { default: m.CreateWatchlistPage }
})
const EditPlannedWatchlistPage = lazy(async () => {
  const m = await import('./pages/CreateWatchlistPage')
  return { default: m.EditPlannedWatchlistPage }
})
const TasteQuizPlayPage = lazy(async () => {
  const m = await import('./pages/TasteQuizPlayPage')
  return { default: m.TasteQuizPlayPage }
})
const TasteQuizInvitePage = lazy(async () => {
  const m = await import('./pages/TasteQuizInvitePage')
  return { default: m.TasteQuizInvitePage }
})
const TasteQuizInviteLandingPage = lazy(async () => {
  const m = await import('./pages/TasteQuizInviteLandingPage')
  return { default: m.TasteQuizInviteLandingPage }
})
const TasteQuizStatsPage = lazy(async () => {
  const m = await import('./pages/TasteQuizStatsPage')
  return { default: m.TasteQuizStatsPage }
})
const MonthlyRecapPage = lazy(async () => {
  const m = await import('./pages/MonthlyRecapPage')
  return { default: m.MonthlyRecapPage }
})
const YearRecapPage = lazy(async () => {
  const m = await import('./pages/YearRecapPage')
  return { default: m.YearRecapPage }
})
const PublicYearRecapPage = lazy(async () => {
  const m = await import('./pages/PublicYearRecapPage')
  return { default: m.PublicYearRecapPage }
})
const WeeklyDigestPage = lazy(async () => {
  const m = await import('./pages/WeeklyDigestPage')
  return { default: m.WeeklyDigestPage }
})
const CollectionDetailPage = lazy(async () => {
  const m = await import('./pages/CollectionDetailPage')
  return { default: m.CollectionDetailPage }
})
const CollectionsIndexPage = lazy(async () => {
  const m = await import('./pages/CollectionsIndexPage')
  return { default: m.CollectionsIndexPage }
})
const LoginPage = lazy(async () => {
  const m = await import('./pages/LoginPage')
  return { default: m.LoginPage }
})

export function AppRoutes() {
  return (
    <Suspense fallback={<RoutePageFallback />}>
      <Routes>
        <Route path="/login" element={<LoginPage />} />
        <Route path="/" element={<AppShell />}>
          <Route index element={<RequireAuth><FeedPage /></RequireAuth>} />
          <Route path="search" element={<SearchPage />} />
          <Route path="collections" element={<CollectionsIndexPage />} />
          <Route path="collections/:slug" element={<CollectionDetailPage />} />
          <Route path="cards/new" element={<CreateCardPage />} />
          <Route path="watchlist/new" element={<RequireAuth><CreateWatchlistPage /></RequireAuth>} />
          <Route path="profile" element={<RequireAuth><ProfilePage /></RequireAuth>} />
          <Route path="profile/edit" element={<RequireAuth><ProfileEditPage /></RequireAuth>} />
          <Route path="profile/subscriptions" element={<RequireAuth><SubscriptionsPage /></RequireAuth>} />
        </Route>
        <Route path="/u/:userId" element={<PublicProfilePage />} />
        <Route path="/u/:userId/subscriptions" element={<RequireAuth><SubscriptionsPage /></RequireAuth>} />
        <Route path="/u/:userId/year/:year" element={<PublicYearRecapPage />} />
        <Route path="/films/:filmId" element={<FilmDetailPage />} />
        <Route path="/films/:filmId/watch" element={<RequireAuth><FilmWatchPage /></RequireAuth>} />
        <Route path="/watch-party/:inviteSlug" element={<RequireAuth><WatchPartyRedirectPage /></RequireAuth>} />
        <Route path="/directors" element={<DirectorsIndexPage />} />
        <Route path="/directors/:kinopoiskId" element={<DirectorDetailPage />} />
        <Route path="/actors/:kinopoiskId" element={<ActorDetailPage />} />
        <Route path="/franchises/:franchiseKey" element={<FranchiseDetailPage />} />
        <Route path="/genres" element={<GenresIndexPage />} />
        <Route path="/genres/:slug" element={<GenreDetailPage />} />
        <Route path="/catalog/:catalogItemId" element={<CatalogDetailPage />} />
        <Route path="/games/:catalogItemId" element={<CatalogDetailPage />} />
        <Route path="/feed-posts/:postId" element={<FeedPostDetailPage />} />
        <Route path="/cards/:cardId" element={<MovieCardDetailPage />} />
        <Route path="/cards/:cardId/share" element={<RequireAuth><ShareMovieCardPage /></RequireAuth>} />
        <Route path="/cards/:cardId/edit" element={<EditMovieCardPage />} />
        <Route path="/cards/:cardId/edit-planned" element={<EditPlannedWatchlistPage />} />
        <Route path="/taste-quiz/play/:ownerId" element={<RequireAuth><TasteQuizPlayPage /></RequireAuth>} />
        <Route path="/taste-quiz/invite/:inviteToken" element={<RequireAuth><TasteQuizInviteLandingPage /></RequireAuth>} />
        <Route path="/taste-quiz/invite" element={<RequireAuth><TasteQuizInvitePage /></RequireAuth>} />
        <Route path="/taste-quiz/stats" element={<RequireAuth><TasteQuizStatsPage /></RequireAuth>} />
        <Route path="/me/recap/:year/:month" element={<RequireAuth><MonthlyRecapPage /></RequireAuth>} />
        <Route path="/me/recap/latest" element={<RequireAuth><MonthlyRecapPage /></RequireAuth>} />
        <Route path="/me/digest/month/:year/:month" element={<RequireAuth><MonthlyRecapPage /></RequireAuth>} />
        <Route path="/me/digest/month/latest" element={<RequireAuth><MonthlyRecapPage /></RequireAuth>} />
        <Route path="/me/digest/week/:periodKey" element={<RequireAuth><WeeklyDigestPage /></RequireAuth>} />
        <Route path="/me/digest/week/latest" element={<RequireAuth><WeeklyDigestPage /></RequireAuth>} />
        <Route path="/me/year/:year" element={<RequireAuth><YearRecapPage /></RequireAuth>} />
        <Route path="/me/year/latest" element={<RequireAuth><YearRecapPage /></RequireAuth>} />
      </Routes>
    </Suspense>
  )
}
