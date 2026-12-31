# checks

Commands that check a Go repository before a change goes in. They need no installation, only Go and Git.

| Command | What it does |
|---|---|
| `covercheck` | Checks how much of a change the tests run, and that the total does not fall |
| `check-private` | Looks for e-mails, home folders, addresses of servers and private keys in what a change adds |
| `licenses` | Writes the licences of all that a binary contains, and refuses one that does not go with Apache-2.0 |

```bash
go run github.com/capikit/checks/cmd/check-private@v0.1.1 origin/main HEAD

go test -coverpkg=./... -coverprofile=cover.out ./...
go run github.com/capikit/checks/cmd/covercheck@v0.1.1 -profile cover.out -base origin/main

go run github.com/capikit/checks/cmd/licenses@v0.1.1 ./cmd/shop > THIRD_PARTY_NOTICES.txt
```

`covercheck` keeps the total in `.coverage-baseline`. `licenses` also lists the packages of a web interface in `internal/ui/web`, when there is one. The beginning of each `main.go` says what else a command takes.

[AGENTS.md](AGENTS.md) says how it is changed. The licence is [Apache-2.0](LICENSE).
