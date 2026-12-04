# simple_go_wasm_tictactoe

A simple Tic-Tac-Toe (Tris) game written in Go, compiled to WebAssembly with TinyGo, and served with a zero-dependency static HTML/CSS frontend.

## Nix Quickstart

Build the TinyGo WebAssembly bundle (`index.html`, `main.wasm`, `wasm_exec.js`):

```sh
nix build
```

Serve the built app locally (defaults to port `8080`, or pass a port argument):

```sh
nix run
# or: nix run . -- 3000
```

Run Go unit tests and the TinyGo WASM runtime smoke test:

```sh
nix flake check
```

Enter a development shell with `go`, `tinygo`, `gopls`, `python3`, and `nodejs`:

```sh
nix develop
```

To build the larger standard Go WASM bundle for comparison:

```sh
nix build .#tris-wasm-go
```

## Manual TinyGo Build

```sh
mkdir -p dist
tinygo build -o dist/main.wasm -target wasm -no-debug ./cmd/wasm_tictactoe
cp web/index.html dist/index.html
cp "$(tinygo env TINYGOROOT)/targets/wasm_exec.js" dist/wasm_exec.js
```
