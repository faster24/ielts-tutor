#!/usr/bin/env bash
# One-time setup for Speak on macOS or Linux. Afterwards start the app with ./init.sh
# Usage: ./install.sh [--yes] [--no-models] [--dev]
#   --yes        install missing tools without asking
#   --no-models  skip pre-downloading the Kokoro TTS and Whisper ASR models (they download on first use instead)
#   --dev        also install the Playwright browser for the e2e tests
set -euo pipefail
cd "$(dirname "$0")"

YES=0 MODELS=1 DEV=0
for a in "$@"; do
  case $a in
    --yes|-y) YES=1 ;;
    --no-models) MODELS=0 ;;
    --dev) DEV=1 ;;
    -h|--help) sed -n '2,6p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
    *) echo "unknown option: $a" >&2; exit 2 ;;
  esac
done

say()  { printf '\033[1m==> %s\033[0m\n' "$*"; }
warn() { printf '\033[33mwarn:\033[0m %s\n' "$*" >&2; }
die()  { printf '\033[31merror:\033[0m %s\n' "$*" >&2; exit 1; }
has()  { command -v "$1" >/dev/null 2>&1; }
ask()  { [[ $YES == 1 ]] && return 0; read -r -p "$1 [y/N] " r; [[ $r == [yY]* ]]; }
# version_ge 1.22.3 1.21 -> true
version_ge() { [[ "$(printf '%s\n%s\n' "$2" "$1" | sort -V | head -n1)" == "$2" ]]; }

# ---------- platform ----------
OS=$(uname -s)
ARCH=$(uname -m)
case $OS in
  Darwin)
    [[ $ARCH == arm64 ]] || warn "Intel Macs are not supported by current PyTorch wheels; the speech service may fail to install."
    has brew || die "Homebrew is required on macOS: https://brew.sh"
    PM=brew ;;
  Linux)
    if has apt-get; then PM=apt
    elif has dnf; then PM=dnf
    elif has pacman; then PM=pacman
    elif has zypper; then PM=zypper
    elif has brew; then PM=brew
    else PM=none; fi ;;
  *) die "unsupported OS: $OS (macOS and Linux only)" ;;
esac
say "platform: $OS $ARCH, package manager: $PM"

# pkg_install <brew> <apt> <dnf> <pacman> <zypper>: install one tool with the platform package manager.
pkg_install() {
  case $PM in
    brew)   brew install "$1" ;;
    apt)    sudo apt-get update -qq && sudo apt-get install -y "$2" ;;
    dnf)    sudo dnf install -y "$3" ;;
    pacman) sudo pacman -S --needed --noconfirm "$4" ;;
    zypper) sudo zypper install -y "$5" ;;
    *) return 1 ;;
  esac
}

# ---------- prerequisites ----------
# Go: any go >= 1.21 fetches the toolchain go.mod asks for (GOTOOLCHAIN=auto).
go_ok() { has go && version_ge "$(go env GOVERSION | sed 's/^go//; s/[-+].*//')" 1.21; }
if ! go_ok; then
  ask "Go >= 1.21 not found. Install it with $PM?" && pkg_install go golang-go golang go go || true
  go_ok || die "Go >= 1.21 is required: https://go.dev/dl/"
fi
say "go $(go env GOVERSION)"

# Node: Vite 8 and oxlint need ^20.19 or >= 22.12.
node_ok() {
  has node && has npm || return 1
  local v; v=$(node -p 'process.versions.node')
  { version_ge "$v" 20.19.0 && ! version_ge "$v" 21.0.0; } || version_ge "$v" 22.12.0
}
if ! node_ok; then
  ask "Node.js (^20.19 or >= 22.12) not found. Install it with $PM?" && pkg_install node nodejs nodejs nodejs nodejs || true
  [[ $PM != brew ]] && has node && ! has npm && { pkg_install npm npm npm npm npm || true; } # distros split npm out
  node_ok || die "Node.js ^20.19 or >= 22.12 is required (your distro's version may be too old): https://nodejs.org or https://github.com/nvm-sh/nvm"
fi
say "node $(node -v)"

# uv: manages the speech service's Python 3.12 venv (it downloads Python itself).
if ! has uv; then
  if ask "uv (Python package manager) not found. Install it?"; then
    if [[ $PM == brew ]]; then brew install uv
    else curl -LsSf https://astral.sh/uv/install.sh | sh; export PATH="$HOME/.local/bin:$PATH"; fi
  fi
  has uv || die "uv is required: https://docs.astral.sh/uv/getting-started/installation/"
fi
say "$(uv --version)"

# Claude Code CLI: the tutor and the examiner. Needs a one-time login.
if ! has claude; then
  if ask "Claude Code CLI not found (needed for tutor replies and scoring). Install it?"; then
    curl -fsSL https://claude.ai/install.sh | bash
    export PATH="$HOME/.local/bin:$PATH"
  fi
fi
has claude && say "claude $(claude --version 2>/dev/null | head -n1)" || warn "claude CLI missing: tutor replies and band scores will fail (install: https://claude.com/claude-code, or set CLAUDE_BIN)"

# ---------- project ----------
say "speech service: speech/.venv (Python 3.12, CPU torch)"
if [[ ! -x speech/.venv/bin/python ]]; then
  uv venv -q --python 3.12 speech/.venv
fi
# The CPU index has Linux and Apple Silicon wheels; it avoids pulling CUDA on Linux.
uv pip install -q --python speech/.venv/bin/python torch --index-url https://download.pytorch.org/whl/cpu
uv pip install -q --python speech/.venv/bin/python -r speech/requirements.txt

say "frontend: npm ci"
(cd frontend && npm ci --no-audit --no-fund)

say "backend: go mod download + build check"
(cd backend && go mod download && go build ./...)

mkdir -p data/cache

if [[ $MODELS == 1 ]]; then
  say "downloading models (Kokoro TTS + Whisper ${ASR_MODEL:-small.en}); first time takes a few minutes"
  # Same calls as the speech service's warmup(); fills the Hugging Face cache.
  (cd speech && .venv/bin/python -c 'from engines import Kokoro, Whisper; Kokoro().synthesize("Hello."); Whisper().load(); print("models ready")')
fi

if [[ $DEV == 1 ]]; then
  say "dev: Playwright chromium"
  (cd frontend && npx playwright install chromium)
fi

say "done"
has claude && echo "If you have not yet, log in once: run 'claude' and follow the prompts."
echo "Start the app:  ./init.sh   then open http://localhost:5173"
