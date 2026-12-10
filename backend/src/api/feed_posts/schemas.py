from __future__ import annotations

from datetime import datetime
from uuid import UUID

from pydantic import BaseModel, ConfigDict, Field

from api.cards.schemas import (
    ReferencedInlineUserCardSnippetResponse,
    ReferencedMentionSnippetResponse,
    UserCardCommentAuthorResponse,
)
from api.reactions.schemas import ReactionSummaryResponse


class FeedPostCreateRequest(BaseModel):
    body: str = Field(default='')
    image_url: str | None = Field(default=None, max_length=2048)
    referenced_movie_card_id: int | None = Field(default=None, ge=1)
    source_comment_id: int | None = Field(default=None, ge=1)
    achievement_id: int | None = Field(default=None, ge=1)

    model_config = ConfigDict(extra='forbid')


class FeedPostImageUploadResponse(BaseModel):
    url: str


class FeedPostResponse(BaseModel):
    id: int
    user_id: UUID
    body: str
    image_url: str | None
    referenced_movie_card_id: int | None = Field(validation_alias='referenced_card_id')
    source_comment_id: int | None
    achievement_id: int | None = None
    created_at: datetime

    model_config = ConfigDict(from_attributes=True)


class FeedPostCommentResponse(BaseModel):
    id: int
    feed_post_id: int
    parent_comment_id: int | None
    text: str
    created_at: datetime
    replies_count: int = 0
    total_descendants_count: int = 0
    author: UserCardCommentAuthorResponse
    reactions: ReactionSummaryResponse = Field(default_factory=ReactionSummaryResponse)
    referenced_movie_cards: list[ReferencedInlineUserCardSnippetResponse] = Field(
        default_factory=list,
    )
    referenced_mentions: list[ReferencedMentionSnippetResponse] = Field(
        default_factory=list,
    )


class FeedPostCommentListResponse(BaseModel):
    items: list[FeedPostCommentResponse]
    next_cursor: str | None = None


class FeedPostCommentCreateRequest(BaseModel):
    text: str = Field(..., min_length=1, max_length=250)
    parent_comment_id: int | None = Field(default=None, ge=1)

    model_config = ConfigDict(extra='forbid')


class FeedPostCommentUpdateRequest(BaseModel):
    text: str = Field(..., min_length=1, max_length=250)

    model_config = ConfigDict(extra='forbid')


class FeedPostUpdateRequest(BaseModel):
    body: str = Field(..., min_length=0, max_length=100_000)

    model_config = ConfigDict(extra='forbid')
