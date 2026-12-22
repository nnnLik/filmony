package cards

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

func followingPartsFromRow(
	userID uuid.UUID,
	profileSlug string,
	username, firstName, lastName, photoURL, displayName pgtype.Text,
	cardID int32,
	rating float64,
	isPlanned bool,
) viewerParts {
	return viewerParts{
		userID: userID, profileSlug: profileSlug,
		username: pgconv.TextPtr(username), firstName: pgconv.TextPtr(firstName),
		lastName: pgconv.TextPtr(lastName), photoURL: pgconv.TextPtr(photoURL),
		displayName: pgconv.TextPtr(displayName),
		cardID:      int(cardID), rating: rating, isPlanned: isPlanned,
	}
}

func commentFromListRow(
	id int32,
	cardID int32,
	parentID pgtype.Int4,
	text string,
	imageURL pgtype.Text,
	created pgtype.Timestamp,
	authorID uuid.UUID,
	profileSlug string,
	username, firstName, lastName, photoURL, displayName pgtype.Text,
) Comment {
	var parent *int
	if parentID.Valid {
		p := int(parentID.Int32)
		parent = &p
	}
	var createdAt time.Time
	if created.Valid {
		createdAt = created.Time
	}
	return Comment{
		ID: int(id), MovieCardID: int(cardID), ParentCommentID: parent,
		Text: text, ImageURL: pgconv.TextPtr(imageURL), CreatedAt: createdAt,
		Author: CommentAuthor{
			ID: authorID, ProfileSlug: profileSlug,
			Username: pgconv.TextPtr(username), FirstName: pgconv.TextPtr(firstName),
			LastName: pgconv.TextPtr(lastName), PhotoURL: pgconv.TextPtr(photoURL),
			DisplayName: pgconv.TextPtr(displayName),
		},
	}
}

func genresFromSQLC(raw []byte) []string {
	if len(raw) == 0 {
		return nil
	}
	var out []string
	if json.Unmarshal(raw, &out) == nil {
		return out
	}
	return nil
}

func hydrateRowFromSQLC(row db.ListUserCardsForHydrateByIDsRow) loadedRow {
	return loadedRow{
		id:             int(row.ID),
		catID:          int(row.UserCardCategoryID),
		userID:         pgconv.FromUUID(row.UserID),
		provider:       row.Provider,
		company:        row.Company,
		moodB:          row.MoodBefore,
		moodA:          row.MoodAfter,
		watch:          row.WatchNote,
		externalID:     pgconv.TextPtr(row.ExternalID),
		displayTitle:   pgconv.TextPtr(row.DisplayTitle),
		sourceURL:      pgconv.TextPtr(row.SourceUrl),
		audio:          pgconv.TextPtr(row.AudioUrl),
		filmID:         pgconv.Int4Ptr(row.FilmID),
		kpID:           pgconv.Int4Ptr(row.KinopoiskID),
		genres:         genresFromSQLC(row.Genres),
		dirKp:          pgconv.Int4Ptr(row.PrimaryDirectorKinopoiskID),
		dirName:        pgconv.TextPtr(row.PrimaryDirectorName),
		filmTitle:      pgconv.TextPtr(row.Title),
		filmYear:       pgconv.Int4Ptr(row.Year),
		poster:         pgconv.TextPtr(row.PosterUrl),
		cover:          pgconv.TextPtr(row.DisplayCoverUrl),
		gameReleased:   pgconv.TextPtr(row.Released),
		gameBackground: pgconv.TextPtr(row.BackgroundImage),
		gameDescription: func() *string {
			if row.Description_2.Valid {
				return &row.Description_2.String
			}
			return nil
		}(),
		displaySummary: pgconv.TextPtr(row.DisplaySummary),
		filmShort:      pgconv.TextPtr(row.ShortDescription),
		filmLong:       pgconv.TextPtr(row.Description),
		catItem:        pgconv.Int4Ptr(row.CatalogItemID),
		rating:         row.Rating,
		isFavorite:     row.IsFavorite,
		isPlanned:      row.IsPlanned,
		slug:           row.ProfileSlug,
		username:       pgconv.TextPtr(row.Username),
		firstName:      pgconv.TextPtr(row.FirstName),
		lastName:       pgconv.TextPtr(row.LastName),
		photoURL:       pgconv.TextPtr(row.PhotoUrl),
		displayName:    pgconv.TextPtr(row.DisplayName),
	}
}
