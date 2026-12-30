# ow-tracker

Live site: https://overwatch.israelimru.com

![table](images/ow-tracker-table.png)

## Overview

I wanted a fun way to track stats for the group I play Overwatch with every week.
It pulls stats daily from the free [OverFast API](https://overfast-api.tekrop.fr/),
grabs the latest data for the current season (Competitive and Quick Play), and shows
it in one table for our group.

There's also a Trends page with season-long stats, like who has the best healing per 10 minutes.

The main motivation for building this was to clown on my friends who were one-tricking their heroes,
but this site may have altered history, as nobody is one-tricking as badly as I had thought.

## Stack

- **Data fetching:** Go, run daily by a cron job (bash script)
- **Frontend:** Svelte
- **Data source:** OverFast API

## How I Built It

I built this iteratively with Claude over a few weeks, and my friends were the user testers.

- **I set the direction:** what stats mattered to us, how the table and Trends page
  should work, and what to build next based on what my friends asked for
  (e.g. which stats to show in the table, since many are discarded).
- **Claude wrote most of the code**, especially the Svelte frontend. I reviewed the changes,
  ran them locally, and checked the numbers against the raw OverFast responses.
- **Things I had to fix or steer:** how the table displays on mobile, which stats make the cut,
  and which trends could be funny to include (like endorsement level, since one of the lads
  has trouble keeping up his "friendliness level").

## Running It Locally

Requirements: Go (latest, see `backend/go.mod`), Node v24

1. Build the backend tools

   ```bash
   cd backend
   go build -o bin/fetcher ./cmd/fetcher
   go build -o bin/loader ./cmd/loader
   ```

2. Fetch stats and build the data files

   ```bash
   ./bin/fetcher -data ./data
   ./bin/loader -data ./data -out ./output/latest.json
   ```

3. Run the frontend

   ```bash
   cd ../frontend
   npm install
   npm run dev
   ```

To run the tests:

```bash
cd backend
go test ./...
```

In production, `deploy.sh` runs these steps daily via cron and copies the built site to the web server.

## Tracking Your Own Players

Players are hardcoded in `backend/overfast/fetch.go`. Replace the BattleTags with your own group's,
using the format `Name-12345` (the `#` in a BattleTag becomes a `-`):

```go
const (
    PLAYER1 = "YourName-12345"
    PLAYER2 = "FriendName-67890"
)
```

Then make sure each one is included wherever the player list is built in the same file,
rebuild the fetcher, and rerun the fetch and load steps.

Note: profiles must be set to public in Overwatch for OverFast to return stats.

## Known Issues

One player's stats stopped updating partway through the season. After digging into it,
the issue appears to be on Blizzard's side: their public profile data isn't being refreshed,
so OverFast returns stale stats for that player. The loader handles this by continuing with
the last good snapshot instead of failing the whole update.
