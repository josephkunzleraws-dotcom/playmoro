# Playmoro

Parent site for every game: [playmoro.io](https://playmoro.io). Each game is meant to launch on its own subdomain, with its own frontend release, and share one platform behind them.

This repo is the monorepo. The games are moved here as they already run. The shared platform is not built yet.

## Games

| App | Today | Intended host |
| --- | --- | --- |
| [apps/overlap](apps/overlap) | Served with Shadow from one container. SQLite on that container | `overlap.playmoro.io` |
| [apps/shadow](apps/shadow) | Served with Overlap from one container | `shadow.playmoro.io` |
| [apps/kingdom](apps/kingdom) | Daily five-castle siege, served from the same container | `kingdom.playmoro.io` |
| [apps/letter-duel](apps/letter-duel) | Kept in the repo, not deployed | |
| [apps/playmoro](apps/playmoro) | The one server. Routes each subdomain to its game | |
| [apps/home](apps/home) | Static page on CloudFront | `playmoro.io` |

Run a game from its own directory. Nothing at the repo root starts them.

```bash
cd apps/overlap && npm install && npm run build && go run ./cmd/overlap
cd apps/shadow && go run ./cmd/shadow
cd apps/kingdom && npm install && npm run dev
cd apps/letter-duel && go run ./cmd/letterduel
```

## Layout

```
apps/          one directory per game, plus platform-api when the shared service exists
packages/      shared TypeScript later: auth, social, leaderboards, payments, analytics, game-sdk, ui, database
infra/         AWS CDK and shared images, when hosting moves off the two separate services
```

`packages/` and `infra/` are reserved. They do not contain implementations yet.

Frontends will deploy on their own (S3 and CloudFront per game). A shared ECS service and Postgres will hold accounts, friends, scores, and game state. A game gets its own service only when it needs realtime play, heavy computation, or isolation. Daily, trivia, word, and async games stay on the shared service.

pnpm workspaces and Turborepo come in when those shared packages are TypeScript. Overlap's Vite app is the only JavaScript package today, and it still installs from `apps/overlap`.

The older repositories stay where they are: [krillion](https://github.com/josephkunzleraws-dotcom/krillion) and [letter-duel](https://github.com/josephkunzleraws-dotcom/letter-duel). New work lands here.
