# cli

`reveng`, the RevEng.AI command-line interface.

## Install

```sh
go install github.com/RevEngAI/cli/cmd/reveng@latest
```

## Usage

```sh
reveng login                 # prompts for the API key; or --api-key / $REVENG_API_KEY
reveng upload a.exe b.so     # uploads and starts analyses; prints "<sha256>  <path>  <analysis URL>"
reveng upload --visibility private --platform linux --isa x86_64 --file-format elf a.out
```

Credentials live in `~/.reai/reai.json`, shared with the RevEng.AI Ghidra plugin. If the plugin is already configured, `upload` works without `login`.
