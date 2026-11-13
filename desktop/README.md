# desktop

Wails v3 shell. Run Wails commands from this folder (`wails3 dev`, `wails3 build`, `wails3 generate bindings -clean=true -ts`), or use the root `pnpm` scripts.

- `main.go` registers `core/api.Service` with Wails. Keep it thin.
- `platform/` (to come): keychain, file watching, dialogs, OS integration. Implements interfaces from `core/secrets` etc.
- `frontend/` is the Vite app. It imports shared code from `ui/*`; `src/bridge/wails.ts` adapts the generated bindings to the `@pressroom/bridge` interface.
- `frontend/bindings/` is generated. It is committed so API changes show up in review; regenerate after changing `core/api`.
- `build/` holds Wails packaging config per OS (`config.yml` has app name/ID).
