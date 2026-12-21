# NPS Web Frontend (Vue 3 + shadcn-vue)

Vue 3 SPA built with Vite, Tailwind CSS v4 and shadcn-vue components (Reka UI).

## Build

```bash
cd web/frontend
npm install
npm run build
```

The production bundle is written to `web/static/app/` and embedded into the Go
binary via `web/embed.go` (`//go:embed static`). Rebuild the Go binary after a
frontend build:

```bash
go build ./cmd/nps
```

## Development

Start the Go backend (with the regular config), then run `npm run dev` inside
`web/frontend`. API calls use `window.__NPS_BOOTSTRAP__.webBaseUrl`, so proxy
the backend URL or point `webBaseUrl` in `index.html` to the running server.

Translations are loaded at runtime from `web/static/page/languages.xml`.
