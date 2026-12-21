package card

// RatedCardSQLSuffix is appended to queries after WHERE (no leading AND).
const RatedCardSQLSuffix = `uc.is_planned IS FALSE AND uc.rating >= 1 AND uc.film_id IS NOT NULL`
