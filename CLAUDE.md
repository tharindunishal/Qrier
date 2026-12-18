@AGENTS.md

## Claude Code notes

- All project guidance lives in AGENTS.md (imported above). Update that file, not this one, unless a note applies only to Claude Code.
- Before committing, run `gofmt -l .`, `go vet ./...`, `GOOS=windows go vet ./...` (Windows-only files aren't checked otherwise), `GOOS=darwin go vet ./...` (keeps the planned macOS build compiling) and `make test`. If `make` isn't installed, `go test ./...` is the same.
- After a change, give the maintainer a short summary of what changed and any Go concepts worth knowing.
- Never claim Windows, macOS or Android behaviour works unless the maintainer has tested it on a device (see "Real-device testing status" in AGENTS.md).
