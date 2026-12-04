{
  description = "Tic-Tac-Toe (Tris) compiled to WebAssembly with TinyGo";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";
  };

  outputs =
    { self, nixpkgs }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "x86_64-darwin"
        "aarch64-darwin"
      ];
      forAllSystems =
        f:
        nixpkgs.lib.genAttrs systems (
          system:
          f {
            inherit system;
            pkgs = nixpkgs.legacyPackages.${system};
          }
        );
    in
    {
      packages = forAllSystems (
        { system, pkgs }:
        let
          src = pkgs.lib.cleanSource ./.;

          tris-wasm = pkgs.stdenvNoCC.mkDerivation {
            pname = "tris-wasm";
            version = "2.1.0";
            inherit src;

            nativeBuildInputs = [
              pkgs.tinygo
              pkgs.go
            ];

            buildPhase = ''
              runHook preBuild
              export HOME="$TMPDIR"
              export GOCACHE="$TMPDIR/go-cache"
              export XDG_CACHE_HOME="$TMPDIR/cache"
              tinygo build -o main.wasm -target wasm -no-debug ./cmd/wasm_tictactoe
              runHook postBuild
            '';

            installPhase = ''
              runHook preInstall
              mkdir -p "$out"
              cp main.wasm "$out/main.wasm"
              cp web/index.html "$out/index.html"
              cp "${pkgs.tinygo}/share/tinygo/targets/wasm_exec.js" "$out/wasm_exec.js"
              wasm_hash=$(sha256sum "$out/main.wasm" | cut -c1-8)
              js_hash=$(sha256sum "$out/wasm_exec.js" | cut -c1-8)
              sed -i \
                -e "s|\"main\.wasm\"|\"main.wasm?v=$wasm_hash\"|g" \
                -e "s|\"wasm_exec\.js\"|\"wasm_exec.js?v=$js_hash\"|g" \
                "$out/index.html"
              runHook postInstall
            '';
          };

          tris-wasm-go = pkgs.stdenvNoCC.mkDerivation {
            pname = "tris-wasm-go";
            version = "2.1.0";
            inherit src;

            nativeBuildInputs = [ pkgs.go ];

            buildPhase = ''
              runHook preBuild
              export HOME="$TMPDIR"
              export GOCACHE="$TMPDIR/go-cache"
              GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o main.wasm ./cmd/wasm_tictactoe
              runHook postBuild
            '';

            installPhase = ''
              runHook preInstall
              mkdir -p "$out"
              cp main.wasm "$out/main.wasm"
              cp web/index.html "$out/index.html"
              cp "${pkgs.go}/share/go/lib/wasm/wasm_exec.js" "$out/wasm_exec.js"
              wasm_hash=$(sha256sum "$out/main.wasm" | cut -c1-8)
              js_hash=$(sha256sum "$out/wasm_exec.js" | cut -c1-8)
              sed -i \
                -e "s|\"main\.wasm\"|\"main.wasm?v=$wasm_hash\"|g" \
                -e "s|\"wasm_exec\.js\"|\"wasm_exec.js?v=$js_hash\"|g" \
                "$out/index.html"
              runHook postInstall
            '';
          };
        in
        {
          default = tris-wasm;
          inherit tris-wasm tris-wasm-go;
        }
      );

      apps = forAllSystems (
        { system, pkgs }:
        {
          default = {
            type = "app";
            meta.description = "Serve Tris WASM locally without browser caching";
            program = pkgs.lib.getExe (
              pkgs.writeShellApplication {
                name = "serve-tris-wasm";
                runtimeInputs = [ pkgs.python3 ];
                text = ''
                  port="''${1:-8080}"
                  echo "Serving Tris WASM at http://localhost:$port"
                  exec python3 - "$port" "${self.packages.${system}.default}" <<'PY'
                  import functools
                  import http.server
                  import sys

                  port = int(sys.argv[1])
                  directory = sys.argv[2]

                  class NoCacheHandler(http.server.SimpleHTTPRequestHandler):
                      def send_head(self):
                          for hdr in ("If-Modified-Since", "If-None-Match"):
                              if hdr in self.headers:
                                  del self.headers[hdr]
                          return super().send_head()

                      def send_header(self, keyword, value):
                          if keyword.lower() == "last-modified":
                              return
                          super().send_header(keyword, value)

                      def end_headers(self):
                          self.send_header("Cache-Control", "no-store, no-cache, must-revalidate")
                          self.send_header("Pragma", "no-cache")
                          self.send_header("Expires", "0")
                          super().end_headers()

                  handler = functools.partial(NoCacheHandler, directory=directory)
                  with http.server.ThreadingHTTPServer(("", port), handler) as httpd:
                      httpd.serve_forever()
                  PY
                '';
              }
            );
          };
        }
      );

      checks = forAllSystems (
        { system, pkgs }:
        let
          src = pkgs.lib.cleanSource ./.;
          bundle = self.packages.${system}.default;
        in
        {
          go-tests = pkgs.stdenvNoCC.mkDerivation {
            name = "tris-go-tests";
            inherit src;
            nativeBuildInputs = [ pkgs.go ];
            buildPhase = ''
              export HOME="$TMPDIR"
              export GOCACHE="$TMPDIR/go-cache"
              go test -v ./internal/...
            '';
            installPhase = ''
              touch "$out"
            '';
          };

          wasm-smoke = pkgs.stdenvNoCC.mkDerivation {
            name = "tris-wasm-smoke";
            dontUnpack = true;
            nativeBuildInputs = [ pkgs.nodejs ];
            buildPhase = ''
              node - <<'EOF'
              const assert = require("node:assert/strict");
              const fs = require("node:fs");

              const indexHtml = fs.readFileSync("${bundle}/index.html", "utf8");
              assert.match(indexHtml, /main\.wasm\?v=[0-9a-f]{8}/, "Expected hashed main.wasm URL");
              assert.match(indexHtml, /wasm_exec\.js\?v=[0-9a-f]{8}/, "Expected hashed wasm_exec.js URL");

              const els = {};
              for (let i = 0; i < 9; i++) {
                els[String(i)] = { innerText: "", dataset: {} };
              }
              els.status = { innerText: "" };
              els.difficulty = { value: "" };
              els.aiToggle = { checked: false };

              let lastUpdate = null;
              global.onGameUpdate = (winner, turn, aiEnabled) => {
                lastUpdate = { winner, turn, aiEnabled };
              };

              global.document = {
                getElementById(id) {
                  if (!(id in els)) {
                    throw new Error("Unexpected getElementById: " + id);
                  }
                  return els[id];
                },
              };

              require("${bundle}/wasm_exec.js");
              const go = new Go();
              const wasmBytes = fs.readFileSync("${bundle}/main.wasm");

              WebAssembly.instantiate(wasmBytes, go.importObject)
                .then(({ instance }) => {
                  go.run(instance);

                  assert.equal(els.status.innerText, "Turn: X");
                  assert.equal(els.aiToggle.checked, true);
                  assert.equal(els.difficulty.value, "medium");
                  assert.deepEqual(lastUpdate, { winner: "", turn: "X", aiEnabled: true });

                  global.move(4);
                  assert.equal(els["4"].innerText, "X");
                  assert.equal(els["4"].dataset.mark, "X");
                  const oCount = Array.from({ length: 9 }, (_, i) => els[String(i)].innerText)
                    .filter((v) => v === "O").length;
                  assert.equal(oCount, 1, "Expected AI to reply with one O move");
                  assert.equal(els.status.innerText, "Turn: X");

                  global.changeDifficulty("hard");
                  assert.equal(els.difficulty.value, "hard");

                  // Switch to 2-player mode, reset, and play a top-row X win (0, 1, 2).
                  global.toggleAI();
                  assert.equal(els.aiToggle.checked, false);
                  global.reset();

                  for (const idx of [0, 3, 1, 4, 2]) {
                    global.move(idx);
                  }
                  assert.equal(els.status.innerText, "Winner: X");
                  assert.equal(els["0"].dataset.win, "true");
                  assert.equal(els["1"].dataset.win, "true");
                  assert.equal(els["2"].dataset.win, "true");
                  assert.equal(els["3"].dataset.win, "");
                  assert.deepEqual(lastUpdate, { winner: "X", turn: "X", aiEnabled: false });

                  global.reset();
                  for (let i = 0; i < 9; i++) {
                    assert.equal(els[String(i)].innerText, "");
                    assert.equal(els[String(i)].dataset.mark, "");
                    assert.equal(els[String(i)].dataset.win, "");
                  }
                  assert.equal(els.status.innerText, "Turn: X");
                  assert.equal(els.aiToggle.checked, false);
                  assert.equal(els.difficulty.value, "hard");
                  assert.deepEqual(lastUpdate, { winner: "", turn: "X", aiEnabled: false });

                  console.log("wasm-smoke passed");
                  process.exit(0);
                })
                .catch((err) => {
                  console.error(err);
                  process.exit(1);
                });
              EOF
            '';
            installPhase = ''
              touch "$out"
            '';
          };
        }
      );

      devShells = forAllSystems (
        { pkgs, ... }:
        {
          default = pkgs.mkShell {
            packages = [
              pkgs.go
              pkgs.tinygo
              pkgs.gopls
              pkgs.python3
              pkgs.nodejs
            ];
          };
        }
      );

      formatter = forAllSystems ({ pkgs, ... }: pkgs.nixfmt);
    };
}
