# Result: profile-projector

## Shipped

- Projector UI on `ProfilePage` with sheets for settings, stats, diary.
- API rating range filter + `ratingBucket` URL sync.
- Tests: `ratingSpectrumBuckets`, `ratedCardsListQuery`, deck interaction, diary day select.

## Verified

- `npm ci`, `npm run lint`, `npm test`, `npm run build`, `npm audit --omit=dev --audit-level=high`
- `make backend-format`, `make backend-lint`, `make backend-test`, `make backend-security-audit`, `make backend-build`
- `pre-commit run --all-files`

## Not verified manually

- Gyroscope on physical iOS/Android device.
- Telegram back button with multiple nested overlays in production Mini App.
