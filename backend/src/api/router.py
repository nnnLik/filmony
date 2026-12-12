from fastapi import APIRouter

from api.achievements.routes import router as achievements_router
from api.actors.routes import router as actors_router
from api.auth.routes import router as auth_router
from api.auth.schemas import UserResponse
from api.cards.routes import router as cards_router
from api.catalog.routes import router as catalog_router
from api.collections.routes import (
    me_pins_router as collection_pins_router,
)
from api.collections.routes import (
    profiles_router as profile_collections_router,
)
from api.collections.routes import (
    router as collections_router,
)
from api.controversy.routes import router as controversy_router
from api.developer.routes import router as developer_router
from api.directors.routes import router as directors_router
from api.feed.routes import router as feed_router
from api.feed_posts.routes import router as feed_posts_router
from api.films.routes import router as films_router
from api.franchises.routes import router as franchises_router
from api.gamification.routes import router as gamification_router
from api.gate.routes import router as gate_router
from api.genres.routes import router as genres_router
from api.notifications.routes import router as notifications_router
from api.profile.me_gate_routes import router as profile_me_gate_router
from api.profile.me_routes import router as profile_me_router
from api.profile.users_routes import router as profile_users_router
from api.reactions.routes import router as reactions_router
from api.search.routes import router as search_router
from api.streaks.routes import me_streak_router, streaks_router
from api.taste_quiz.routes import router as taste_quiz_router
from api.watch_parties.routes import router as watch_parties_router
from api.watchlist.routes import router as watchlist_router
from api.year_recap.routes import music_router as year_recap_music_router
from api.year_recap.routes import public_router as year_recap_public_router
from api.year_recap.routes import router as year_recap_router
from deps.auth import CurrentUser
from models.user import User

router = APIRouter(prefix='/api', tags=['api'])

router.include_router(auth_router)
router.include_router(gate_router)
router.include_router(profile_me_gate_router)
router.include_router(cards_router)
router.include_router(catalog_router)
router.include_router(feed_router)
router.include_router(feed_posts_router)
router.include_router(films_router)
router.include_router(reactions_router)
router.include_router(search_router)
router.include_router(notifications_router)
router.include_router(profile_me_router)
router.include_router(achievements_router)
router.include_router(profile_users_router)
router.include_router(watchlist_router)
router.include_router(watch_parties_router)
router.include_router(taste_quiz_router)
router.include_router(streaks_router)
router.include_router(me_streak_router)
router.include_router(controversy_router)
router.include_router(gamification_router)
router.include_router(directors_router)
router.include_router(actors_router)
router.include_router(franchises_router)
router.include_router(genres_router)
router.include_router(collections_router)
router.include_router(collection_pins_router)
router.include_router(profile_collections_router)
router.include_router(developer_router)
router.include_router(year_recap_router)
router.include_router(year_recap_public_router)
router.include_router(year_recap_music_router)


@router.get('/hello')
def api_hello() -> dict[str, str]:
    return {'message': 'Hello from Filmony backend'}


@router.get('/me', response_model=UserResponse)
async def api_me(user: CurrentUser) -> User:
    return user
