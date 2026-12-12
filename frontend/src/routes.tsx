import { lazy } from 'react'
import { Route, Routes } from 'react-router'

import { RequireAuth } from './auth/RequireAuth'
import { AppShell } from './layout/AppShell'
import { FeedPage } from './pages/FeedPage'
import { SearchPage } from './pages/SearchPage'
import { ProfilePage } from './pages/ProfilePage'
import { MovieCardDetailPage } from './pages/MovieCardDetailPage'
import { FilmDetailPage } from './pages/FilmDetailPage'
import { CatalogDetailPage } from './pages/CatalogDetailPage'
import { CollectionsIndexPage } from './pages/CollectionsIndexPage'
import { LazyRoute } from './routes/lazyRoute'
const CreateCardPage = lazy(async () => {
  const m = await import('./pages/CreateCardPage')
  return { default: m.CreateCardPage }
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
const FeedPostDetailPage = lazy(async () => {
  const m = await import('./pages/FeedPostDetailPage')
  return { default: m.FeedPostDetailPage }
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
const LoginPage = lazy(async () => {
  const m = await import('./pages/LoginPage')
  return { default: m.LoginPage }
})
const GateAccessAdminPage = lazy(async () => {
  const m = await import('./pages/GateAccessAdminPage')
  return { default: m.GateAccessAdminPage }
})

export function AppRoutes() {
  return (
    <Routes>
      <Route
        path="/login"
        element={
          <LazyRoute>
            <LoginPage />
          </LazyRoute>
        }
      />
      <Route path="/" element={<AppShell />}>
        <Route index element={<RequireAuth><FeedPage /></RequireAuth>} />
        <Route path="search" element={<SearchPage />} />
        <Route path="collections" element={<CollectionsIndexPage />} />
        <Route
          path="collections/:slug"
          element={
            <LazyRoute>
              <CollectionDetailPage />
            </LazyRoute>
          }
        />
        <Route
          path="cards/new"
          element={
            <LazyRoute>
              <CreateCardPage />
            </LazyRoute>
          }
        />
        <Route
          path="watchlist/new"
          element={
            <LazyRoute>
              <RequireAuth>
                <CreateWatchlistPage />
              </RequireAuth>
            </LazyRoute>
          }
        />
        <Route path="profile" element={<RequireAuth><ProfilePage /></RequireAuth>} />
        <Route
          path="profile/edit"
          element={
            <LazyRoute>
              <RequireAuth>
                <ProfileEditPage />
              </RequireAuth>
            </LazyRoute>
          }
        />
        <Route
          path="profile/gate-access"
          element={
            <LazyRoute>
              <RequireAuth>
                <GateAccessAdminPage />
              </RequireAuth>
            </LazyRoute>
          }
        />
        <Route
          path="profile/subscriptions"
          element={
            <LazyRoute>
              <RequireAuth>
                <SubscriptionsPage />
              </RequireAuth>
            </LazyRoute>
          }
        />
      </Route>
      <Route
        path="/u/:userId"
        element={
          <LazyRoute>
            <PublicProfilePage />
          </LazyRoute>
        }
      />
      <Route
        path="/u/:userId/subscriptions"
        element={
          <LazyRoute>
            <RequireAuth>
              <SubscriptionsPage />
            </RequireAuth>
          </LazyRoute>
        }
      />
      <Route
        path="/u/:userId/year/:year"
        element={
          <LazyRoute>
            <PublicYearRecapPage />
          </LazyRoute>
        }
      />
      <Route path="/films/:filmId" element={<FilmDetailPage />} />
      <Route
        path="/films/:filmId/watch"
        element={
          <LazyRoute>
            <RequireAuth>
              <FilmWatchPage />
            </RequireAuth>
          </LazyRoute>
        }
      />
      <Route
        path="/watch-party/:inviteSlug"
        element={
          <LazyRoute>
            <RequireAuth>
              <WatchPartyRedirectPage />
            </RequireAuth>
          </LazyRoute>
        }
      />
      <Route
        path="/directors"
        element={
          <LazyRoute>
            <DirectorsIndexPage />
          </LazyRoute>
        }
      />
      <Route
        path="/directors/:kinopoiskId"
        element={
          <LazyRoute>
            <DirectorDetailPage />
          </LazyRoute>
        }
      />
      <Route
        path="/actors/:kinopoiskId"
        element={
          <LazyRoute>
            <ActorDetailPage />
          </LazyRoute>
        }
      />
      <Route
        path="/franchises/:franchiseKey"
        element={
          <LazyRoute>
            <FranchiseDetailPage />
          </LazyRoute>
        }
      />
      <Route
        path="/genres"
        element={
          <LazyRoute>
            <GenresIndexPage />
          </LazyRoute>
        }
      />
      <Route
        path="/genres/:slug"
        element={
          <LazyRoute>
            <GenreDetailPage />
          </LazyRoute>
        }
      />
      <Route path="/catalog/:catalogItemId" element={<CatalogDetailPage />} />
      <Route path="/games/:catalogItemId" element={<CatalogDetailPage />} />
      <Route
        path="/feed-posts/:postId"
        element={
          <LazyRoute>
            <FeedPostDetailPage />
          </LazyRoute>
        }
      />
      <Route path="/cards/:cardId" element={<MovieCardDetailPage />} />
      <Route
        path="/cards/:cardId/share"
        element={
          <LazyRoute>
            <RequireAuth>
              <ShareMovieCardPage />
            </RequireAuth>
          </LazyRoute>
        }
      />
      <Route
        path="/cards/:cardId/edit"
        element={
          <LazyRoute>
            <EditMovieCardPage />
          </LazyRoute>
        }
      />
      <Route
        path="/cards/:cardId/edit-planned"
        element={
          <LazyRoute>
            <EditPlannedWatchlistPage />
          </LazyRoute>
        }
      />
      <Route
        path="/taste-quiz/play/:ownerId"
        element={
          <LazyRoute>
            <RequireAuth>
              <TasteQuizPlayPage />
            </RequireAuth>
          </LazyRoute>
        }
      />
      <Route
        path="/taste-quiz/invite/:inviteToken"
        element={
          <LazyRoute>
            <RequireAuth>
              <TasteQuizInviteLandingPage />
            </RequireAuth>
          </LazyRoute>
        }
      />
      <Route
        path="/taste-quiz/invite"
        element={
          <LazyRoute>
            <RequireAuth>
              <TasteQuizInvitePage />
            </RequireAuth>
          </LazyRoute>
        }
      />
      <Route
        path="/taste-quiz/stats"
        element={
          <LazyRoute>
            <RequireAuth>
              <TasteQuizStatsPage />
            </RequireAuth>
          </LazyRoute>
        }
      />
      <Route
        path="/me/recap/:year/:month"
        element={
          <LazyRoute>
            <RequireAuth>
              <MonthlyRecapPage />
            </RequireAuth>
          </LazyRoute>
        }
      />
      <Route
        path="/me/recap/latest"
        element={
          <LazyRoute>
            <RequireAuth>
              <MonthlyRecapPage />
            </RequireAuth>
          </LazyRoute>
        }
      />
      <Route
        path="/me/digest/month/:year/:month"
        element={
          <LazyRoute>
            <RequireAuth>
              <MonthlyRecapPage />
            </RequireAuth>
          </LazyRoute>
        }
      />
      <Route
        path="/me/digest/month/latest"
        element={
          <LazyRoute>
            <RequireAuth>
              <MonthlyRecapPage />
            </RequireAuth>
          </LazyRoute>
        }
      />
      <Route
        path="/me/digest/week/:periodKey"
        element={
          <LazyRoute>
            <RequireAuth>
              <WeeklyDigestPage />
            </RequireAuth>
          </LazyRoute>
        }
      />
      <Route
        path="/me/digest/week/latest"
        element={
          <LazyRoute>
            <RequireAuth>
              <WeeklyDigestPage />
            </RequireAuth>
          </LazyRoute>
        }
      />
      <Route
        path="/me/year/:year"
        element={
          <LazyRoute>
            <RequireAuth>
              <YearRecapPage />
            </RequireAuth>
          </LazyRoute>
        }
      />
      <Route
        path="/me/year/latest"
        element={
          <LazyRoute>
            <RequireAuth>
              <YearRecapPage />
            </RequireAuth>
          </LazyRoute>
        }
      />
    </Routes>
  )
}
