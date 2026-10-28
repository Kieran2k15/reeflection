# RKTube dive frontend (dive.rktube.io)

## Setup (macOS, one time)

```bash
brew install node
cd web/dive
npm install
```

## Run locally

Run local API server http://localhost:8080

```bash
DIVE_BUCKET=rktube-dive-494170326739 scripts/run_local.sh
```

Run local frontend http://localhost:5173

```bash
cd web/dive
npm run dev
```

Open http://localhost:5173

## Build for production

```bash
cd web/dive
npm run build
```

Output goes to `web/dive/dist/`.
