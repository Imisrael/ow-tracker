#!/usr/bin/env bash
set -euo pipefail
export PATH="/home/israel/.nvm/versions/node/v24.19.0/bin:$PATH"
ROOT=/home/israel/development/ow-tracker

cd "$ROOT/backend"
/home/israel/development/ow-tracker/backend/bin/fetcher -data /home/israel/development/ow-tracker/backend/data      # add whatever flags you normally pass

# loader exits 1 on partial failures (one player borked), 2 on fatal.
# Deploy on partial, bail on fatal.
./bin/loader -data ./data -out ./output/latest.json || [ $? -eq 1 ]

cd "$ROOT/frontend"
npm run build
rsync -a --delete build/ /home/israel/sites/ow-tracker/
