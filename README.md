# whoisfreaks CLI

A command line client for every [WhoisFreaks](https://whoisfreaks.com/) API: WHOIS, DNS, domain availability, typosquatting, SSL, geolocation, subdomains, IP and domain reputation, signup fraud, contact details, ASN and IP WHOIS, your account, and database downloads and streams.

The commands are generated from the WhoisFreaks OpenAPI spec and call the [whoisfreaks-go](https://github.com/WhoisFreaks/whoisfreaks-go) SDK, so every operation and API version in the spec has a command.

## Installation

Go 1.21 or newer:

```bash
go install github.com/WhoisFreaks/whoisfreaks-cli/cmd/whoisfreaks@latest
```

From source:

```bash
git clone https://github.com/WhoisFreaks/whoisfreaks-cli.git
cd whoisfreaks-cli
go build -o whoisfreaks ./cmd/whoisfreaks
```

## Authentication

[Sign up](https://whoisfreaks.com/signup) to get an API key, then either export it or pass it on each call:

```bash
export WHOISFREAKS_API_KEY="..."
whoisfreaks whois live whoisfreaks.com --api-key "..."
```

No key is needed for `db status`, the snapshot `status` commands (`db ip-country status` and the like), and anything run with `--sample`.

## Usage

```
whoisfreaks <group> <command> [argument] [flags]
```

Run `whoisfreaks --help` for the groups, and add `--help` to any group or command to see its commands and flags.

```bash
whoisfreaks whois live whoisfreaks.com
whoisfreaks whois bulk --domains a.com,b.com
whoisfreaks whois history whoisfreaks.com
whoisfreaks whois reverse --email someone@example.com --mode mini --page 2
whoisfreaks whois reverse --api-version 3.0 --email someone@example.com --includes all
whoisfreaks whois reverse-count --keyword whoisfreaks
whoisfreaks dns live whoisfreaks.com --type A,MX
whoisfreaks dns history whoisfreaks.com --type A,MX --api-version 2.2
whoisfreaks dns reverse 8.8.8.8 --type a
whoisfreaks domain-availability check whoisfreaks.com --sug --count 5
whoisfreaks ssl lookup whoisfreaks.com --chain
whoisfreaks ip-reputation check 8.8.8.8 --api-version 1.0
whoisfreaks signup-fraud check --email a@b.com --ip 1.2.3.4 --country US
whoisfreaks account usage
whoisfreaks db status
whoisfreaks db threat-feed phishing download --date 2026-12-01 -o phishing.csv.gz
whoisfreaks db threat-feed phishing stream --date 2026-12-01 --limit 100
whoisfreaks db threat-feed phishing stream --sample
whoisfreaks db newly gtld download --whois --date 2026-12-01
```

### Groups

| Group | Commands |
|---|---|
| `whois` | `live`, `bulk`, `history`, `reverse`, `reverse-count` |
| `dns` | `live`, `history`, `reverse`, `bulk` |
| `domain-availability` | `check`, `bulk` |
| `typosquatting` | `domains`, `subdomains` |
| `ssl` | `lookup` |
| `geolocation` | `lookup`, `bulk` |
| `subdomains` | `lookup` |
| `ip-reputation` | `check`, `bulk` |
| `domain-reputation` | `check` |
| `signup-fraud` | `check` |
| `contact-details` | `lookup` |
| `asn-whois` | `lookup` |
| `ip-whois` | `lookup` |
| `account` | `usage`, `rotate-key` |
| `db` | `status`, plus `<dataset> download\|json\|status\|stream` for newly registered, expired, dropped, WHOIS, DNS and subdomain updates, IP country and city, ASN WHOIS, IP WHOIS, IP security and threat feeds |

### Flags

- Each API parameter is a flag named after it in kebab case: `domainName` becomes `--domain-name`, with `--domain` as a short alias. The main value (domain, IP, keyword, ASN) can also be given as the argument.
- `--help` shows each flag's allowed values and default.
- Bulk commands take values comma-separated (`--domains a.com,b.com`), from a file with one value per line (`--file list.txt`), or from stdin with `-`.
- Dates are `yyyy-MM-dd`.
- `account rotate-key` replaces your key, so it needs `--yes`.

### API versions

Where an API has more than one version, `--api-version` picks it:

| Command | Versions | Default |
|---|---|---|
| `whois reverse` | 2.0, 3.0 | 2.0 |
| `dns history` | 2.0, 2.2, 2.3 | 2.3 |
| `dns reverse` | 2.1, 2.2, 2.3 | 2.3 |
| `ssl lookup` | 1.0, 2.0 | 2.0 |
| `ip-reputation check`, `ip-reputation bulk` | 1.0, 2.0 | 2.0 |

`whois reverse` defaults to 2.0 because 3.0 searches by email only. A flag that a version doesn't support is rejected with a message saying which versions do.

### Output

- JSON responses are pretty-printed. `--raw` prints the body unchanged, and `--format xml` asks for XML where the API supports it.
- `download` commands write to `-o file`, or to the file name the server sends (never overwriting an existing file), or to stdout with `-o -`. A download is written to `<file>.part` and renamed once complete.
- `stream` commands write CSV to stdout. `--offset` and `--limit` page through the file, and `--sample` returns the free sample.

### Exit codes

| Code | Meaning |
|---|---|
| 0 | Success |
| 1 | The API returned an error (printed to stderr) or the request failed |
| 2 | Wrong command, flag or value |

## Old flags still work

Commands written for the previous version keep working and behave as before: API errors and invalid flag combinations are printed to stdout (an API error exits 0), and a missing `WHOISFREAKS_API_KEY` stops with the old message on stderr.

| Old | Runs as |
|---|---|
| `-whois -live -domain D` | `whois live D` |
| `-whois -live -bulk -domains A,B` | `whois bulk --domains A,B` |
| `-whois -historical -domain D` | `whois history D` |
| `-whois -reverse -keyword/-email/-owner/-company V [-mini] [-page N]` | `whois reverse --keyword/--email/--owner/--company V [--mode mini] [--page N]` |
| `-dns -live -domain D -dnsType T` | `dns live D --type T` |
| `-dns -historical -domain D -dnsType T [-page N]` | `dns history D --type T --api-version 2.0 [--page N]` |
| `-dns -reverse -value V -dnsType T [-page N]` | `dns reverse V --type T --api-version 2.1 [--page N]` |
| `-domainAvailability -domain D [-sug] [-count N]` | `domain-availability check D [--sug] [--count N]` |
| `-domainAvailability -bulk -domains A,B` | `domain-availability bulk --domains A,B` |
| `-ssl -live -domain D [-chain] [-raw]` | `ssl lookup D --api-version 1.0 [--chain] [--raw-cert]` |

The old commands called the retired v1.0 endpoints. They now call the oldest version still in service, so some field names in the responses differ.

The Go packages in this repository (`whois`, `dns`, `ssl`, `domainavailability`, `modal`) have been removed. Use [whoisfreaks-go](https://github.com/WhoisFreaks/whoisfreaks-go) in Go code.

## Development

The commands in `internal/cli/zz_generated.go` are generated from the spec in the pinned whoisfreaks-go module and from `internal/gen/commands.yaml`. After bumping whoisfreaks-go in `go.mod`, regenerate:

```bash
go run ./internal/gen
```

The generator fails if a spec operation is missing from `commands.yaml` or if the file names one that no longer exists.
