# Filmony Mini App (frontend)

React 19 + TypeScript + Vite. Telegram Mini App UI for Filmony; talks to **Go API** (`filmony-api`).

## Dev

```bash
cd apps/frontend
npm install
npm run dev    # http://127.0.0.1:5176
```

API origin: `VITE_API_ORIGIN` (see `vars/.env.development`).

## Quality

```bash
npm run lint
npm run build
```

Conventions: [`docs/frontend/ui-conventions.md`](../../docs/frontend/ui-conventions.md).