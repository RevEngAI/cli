# cli

`reveng`, the RevEng.AI command-line interface. Upload binaries and start analyses from a terminal or CI job.

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/RevEngAI/cli/main/install.sh | bash
```

Installs the latest release for Linux or macOS (x86_64, arm64) into `/usr/local/bin`, or `~/.local/bin` if that is not writable. Go is not required.

| Variable | Effect |
|---|---|
| `REVENG_VERSION` | Release tag to install, e.g. `v0.2.0`. Default: latest. |
| `REVENG_INSTALL_DIR` | Install directory. |

```sh
curl -fsSL https://raw.githubusercontent.com/RevEngAI/cli/main/install.sh | REVENG_VERSION=v0.2.0 bash
```

Binaries for Linux, macOS and Windows (amd64, arm64) are attached to each [release](https://github.com/RevEngAI/cli/releases). On Windows, download `reveng_windows_<arch>.zip` and put `reveng.exe` on your `PATH`.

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
3. `install.sh` installs the latest release from then on.
