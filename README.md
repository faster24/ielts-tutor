# Speak

English speaking practice app: listen to phrases spoken by a local Kokoro TTS model, repeat, get feedback.

```
./install.sh       # one-time setup, macOS (Apple Silicon) or Linux
./init.sh          # start speech service, API and web app → http://localhost:5173
```

`install.sh` checks for Go (>= 1.21), Node.js (^20.19 or >= 22.12), [uv](https://docs.astral.sh/uv/) and the Claude Code CLI, and offers to install anything missing (Homebrew on macOS; apt, dnf, pacman or zypper on Linux). It then builds `speech/.venv`, installs the frontend and backend dependencies, and downloads the Kokoro and Whisper models. Options: `--yes` (no prompts), `--no-models`, `--dev` (Playwright browser for the e2e tests). Log in to Claude once by running `claude`.

Docs: [CLAUDE.md](CLAUDE.md) · [docs/PRODUCT.md](docs/PRODUCT.md) · [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) · [docs/TEST.md](docs/TEST.md)
