# AGENTS.md

## Repo purpose
- Small Go module (`github.com/huhongjian/learnGo`, see `go.mod`) containing AcWing algorithm problem solutions. Not a library/service.

## Layout / conventions
- Solutions live under `solutions/<topic>/acwing<id>.go` (package name = topic folder, e.g. `package stack`).
- Each solution is an exported function named `AcWing<ID>()` that reads problem input from stdin (`fmt.Scan`/`Scanf`; some use `bufio.Scanner` for large input, e.g. `solutions/others/acwing829.go`) and writes answer to stdout.
- `main.go` is the only runnable entrypoint; it manually calls one solution (currently `basic.AcWing785()`).
- `solutions/<topic>/readme.md` files hold brief topic notes (Chinese). `solutions/dp/` exists but has no `.go` files; some solutions may be stubs (e.g. `solutions/others/acwing154.go`).

## Commands (run from repo root)
- Build/check all packages: `go build ./...`
- Vet: `go vet ./...`
- Run the currently selected solution: `go run .` (expects stdin in the AcWing problem format). To run a different solution, edit `main.go` to import/call the target `AcWing<ID>()` function, then `go run .`.

## Notes
- No tests, no Makefile, no CI. Verify changes with `go build ./...` and `go vet ./...`.
- Keep new solutions consistent with existing pattern (topic package + `AcWing<ID>()` function). Match the input method to the problem's input size.
- `nohup.out` is gitignored/local output; do not commit it.
