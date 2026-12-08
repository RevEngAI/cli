# cli

`reveng`, the RevEng.AI command-line interface. Upload binaries and start analyses from a terminal or CI job.

## Install

Linux and macOS:

```sh
curl -fsSL https://raw.githubusercontent.com/RevEngAI/cli/main/install.sh | bash
```

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/RevEngAI/cli/main/install.ps1 | iex
```

Installs the latest release (amd64 or arm64). Go is not required.

| OS | Default install directory |
|---|---|
| Linux, macOS | `/usr/local/bin`, or `~/.local/bin` if not writable |
| Windows | `%LOCALAPPDATA%\Programs\reveng`, added to your user `PATH` |

Set `REVENG_INSTALL_DIR` to install elsewhere. `install.sh` also works in Git Bash on Windows, installing to `~/bin`. Binaries are also attached to each [release](https://github.com/RevEngAI/cli/releases).

## Log in

```sh
reveng login
```

Prompts for your API key, found under **Settings → API Key** in the [portal](https://portal.reveng.ai), verifies it, and stores it. For scripts, pass it via `$REVENG_API_KEY` instead:

```sh
REVENG_API_KEY=... reveng login
```

| Flag | Default |
|---|---|
| `--api-key` | Prompt, or `$REVENG_API_KEY` |
| `--host` | `https://api.reveng.ai` |
| `--portal` | `https://portal.reveng.ai` |

Credentials are stored in `~/.reai/reai.json`, shared with the RevEng.AI Ghidra plugin. If the plugin is already configured, no login is needed. Use `--config` to point at another file.

## Upload

```sh
reveng upload sample.exe libfoo.so
```

Uploads each file, starts an analysis, and prints one line per file:

```
<sha256>  <path>  https://portal.reveng.ai/analyses/<id>
```

| Flag | Values | Default |
|---|---|---|
| `--visibility` | `public`, `private` | `public` |
| `--platform` | `auto`, `windows`, `linux`, `android` | `auto` |
| `--isa` | `auto`, `x86`, `x86_64`, `arm64` | `auto` |
| `--file-format` | `auto`, `pe`, `elf`, `blob` | `auto` |

`auto` lets the platform detect the value.

```sh
reveng upload --visibility private --platform linux --isa x86_64 --file-format elf ./a.out
```

A file that fails to upload or analyse is reported on stderr; the rest still upload. The exit code is non-zero if any file failed.

## Development

```sh
go test ./...
go run ./cmd/reveng --help
```

### Releasing

Releases are cut by [release-please](https://github.com/googleapis/release-please) from [Conventional Commits](https://www.conventionalcommits.org/) on `main`:

1. Merging to `main` opens or updates a release PR with the next version and changelog.
2. Merging the release PR tags `vX.Y.Z`, publishes the GitHub release, and attaches binaries built by `scripts/build-release.sh`. To rebuild an existing release's binaries, run the **Release** workflow manually with its tag.
3. `install.sh` and `install.ps1` install the latest release from then on.
