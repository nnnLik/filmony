package engagement

import "testing"

func TestReactionNotificationDeepLinkPrefersPost(t *testing.T) {
	postID := 9
	cardID := 3
	link, ok := reactionNotificationDeepLink(Env{BotUsername: "filmony_bot"}, &cardID, &postID)
	if !ok || link == "" {
		t.Fatalf("expected post link, ok=%v link=%q", ok, link)
	}
	cardOnly, _ := reactionNotificationDeepLink(Env{BotUsername: "filmony_bot"}, &cardID, nil)
	if link == cardOnly {
		t.Fatalf("post link should differ from card-only link: %q", link)
	}
}

func TestReactionNotificationDeepLinkFeedPostOnly(t *testing.T) {
	postID := 42
	_, ok := reactionNotificationDeepLink(Env{BotUsername: "filmony_bot"}, nil, &postID)
	if !ok {
		t.Fatal("feed_post_comment must not require card_id for deep link")
	}
}

func TestReactionNotificationDeepLinkMissingTargets(t *testing.T) {
	_, ok := reactionNotificationDeepLink(Env{}, nil, nil)
	if ok {
		t.Fatal("expected false when no ids")
	}
}
