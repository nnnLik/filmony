package reactiontabs

// Tab mirrors Python const.reaction_packs.ReactionPackTab order.
type Tab struct {
	Slug     string
	LabelRU  string
	EmojiDir string
}

// Order is REACTION_TAB_ORDER from Python (category_slug + label_ru + pack folder).
var Order = []Tab{
	{Slug: "pepe", LabelRU: "Пепе", EmojiDir: "25781-pepe-emojigg-pack"},
	{Slug: "meme_pt1", LabelRU: "Базированные", EmojiDir: "57442-meme-pt1-emojigg-pack"},
	{Slug: "cats", LabelRU: "Котики", EmojiDir: "80599-cats-emojigg-pack"},
	{Slug: "cat_memes", LabelRU: "Больше котиков", EmojiDir: "89312-cat-memes-essentials-emojigg-pack"},
	{Slug: "frieren", LabelRU: "Гей?", EmojiDir: "643214-frieren-emojigg-pack"},
	{Slug: "miyu", LabelRU: "Мию", EmojiDir: "cioci-ciocino-miyu-emojigg-pack"},
}
