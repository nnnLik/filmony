package reactiontabs

// Tab mirrors Python const.reaction_packs.ReactionPackTab order.
type Tab struct {
	Slug    string
	LabelRU string
}

// Order is REACTION_TAB_ORDER from Python (category_slug + label_ru).
var Order = []Tab{
	{Slug: "pepe", LabelRU: "Пепе"},
	{Slug: "meme_pt1", LabelRU: "Базированные"},
	{Slug: "cats", LabelRU: "Котики"},
	{Slug: "cat_memes", LabelRU: "Больше котиков"},
	{Slug: "frieren", LabelRU: "Гей?"},
}