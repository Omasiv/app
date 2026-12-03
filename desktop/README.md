# desktop

Wails v3 shell. Run Wails commands from this folder (`wails3 dev`, `wails3 build`, `wails3 generate bindings -clean=true -ts`), or use the root `pnpm` scripts.

- `main.go` registers `core/api.Service` with Wails. Keep it thin.
- `platform/`: keychain, file watching, dialogs, local Git and other OS integration. Implements interfaces from `core`.
- `frontend/` is the Vite app. It imports shared code from `ui/*`; `src/bridge/wails/` adapts the generated bindings to the `@omasiv/bridge` interface, one module per scope (assembled in `index.ts`).
- `frontend/bindings/` is generated. It is committed so API changes show up in review; regenerate after changing `core/api`.
- `build/` holds Wails packaging config per OS (`config.yml` has app name/ID).
