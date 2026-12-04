# Build from source

Use this when you're working on Spacedock itself. It builds the launcher from the
development branch and loads the plugin from your checkout, so local changes take
effect immediately. For a normal install, see [Install Spacedock](../get-started/install.md).

Building needs Go 1.26 or newer, the version `go.mod` declares. A Go 1.21 or
later `go` command downloads the newer toolchain automatically when it needs to.

1. **Clone and build.**

    ```bash
    git clone --branch next https://github.com/spacedock-dev/spacedock
    cd spacedock
    go build -o spacedock ./cmd/spacedock
    ```

2. **Confirm the binary.**

    ```bash
    ./spacedock --version
    ```

    Prints `spacedock <version>` for your local build.

3. **Launch with the adjacent local plugin.**

    ```bash
    ./spacedock claude "your task"
    ```

    The launcher resolves its own executable and validates the adjacent
    `.claude-plugin/plugin.json` before selecting this checkout. Codex does the
    same with `.codex-plugin/plugin.json` through its local marketplace adapter.
    Use `--plugin-dir /another/checkout` before `--` only when you need an
    explicit Spacedock override. On Claude, a plugin directory after `--` is an
    additional host plugin and does not replace Spacedock.

The `next` branch is the development channel. If you want the bleeding edge
without building from source, install the **edge channel** (`spacedock-edge`)
instead — it tracks `next` and ships through the same install path as stable.
For a stable build, use the [Homebrew install](../get-started/install.md).
