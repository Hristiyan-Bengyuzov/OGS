# OGS frontend

React 19 + TypeScript single-page app built with Vite. Routing is client side (React Router), data comes from the Go API through axios.

## Run

```bash
npm install
npm run dev        # http://ogs.localhost:5173
```

To start the backend, MinIO and the frontend together, run `.\dev.ps1` (Windows) or `bash dev.sh` (Linux, macOS) from the repository root instead (see `SETUP.md`).

The dev server proxies `/api` to the Go API on `http://localhost:8080` (set `VITE_API_PROXY` to change it), so start the backend first. Port 5173 is the one the backend's Stripe return URLs point at. Pages on `localhost` are sent on to `ogs.localhost`, because TikTok videos do not play on a site called `localhost`.

```bash
npm run build      # type-check and build to dist/
npm run lint
```

## Layout

| Folder | What lives there |
|---|---|
| `src/api` | axios instance (`client.ts`), the session store (`token.ts`) and the API types (`types.ts`, from `backend/docs/swagger`) |
| `src/services` | one file per API resource; every HTTP call goes through these, never from a component |
| `src/queries` | React Query hooks over the services, plus the shared query keys |
| `src/lib` | auth and cart providers, formatters, the query client, the picture crop, the Markdown of guides, the video platforms guides can show and the unsaved changes |
| `src/components` | layout and shared UI |
| `src/pages` | one file per route in `src/router.tsx` |
| `src/pages/guide` | the parts of the guide page: what readers see and the editor |
| `src/pages/admin` | the administrator pages, loaded only when an administrator opens them |

Components never call axios or `useEffect` for data: they use a hook from `src/queries`, which calls a service.
