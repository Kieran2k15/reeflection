# RKTube dive frontend (dive.rktube.io)

React + TypeScript, built with Vite. Talks to the Go API in `../../api`.

## Dev machine setup (macOS)

```bash
brew install node                      # one time
cd web/dive && npm install             # one time, and after package.json changes
```

## Run locally

### Run API

```
DIVE_BUCKET=rktube-dive-494170326739
scripts/run_local.sh
```

### Run Frontend
# http://localhost:5173

```
cd web/dive
npm run dev            
```
