# WhoisFreaks CLI (`wf`)

A command line client for every [WhoisFreaks](https://whoisfreaks.com/) API: WHOIS, DNS, domain availability, typosquatting, SSL, geolocation, subdomains, IP and domain reputation, signup fraud, contact details, ASN and IP WHOIS, your account, and database downloads and streams.

The commands are generated from the WhoisFreaks OpenAPI spec and call the [whoisfreaks-go](https://github.com/WhoisFreaks/whoisfreaks-go) SDK, so every operation and API version in the spec has a command.

## Installation

Go 1.21 or newer:

```bash
go install github.com/WhoisFreaks/whoisfreaks-cli/cmd/wf@latest
```

This installs the `wf` command.

From source:

```bash
git clone https://github.com/WhoisFreaks/whoisfreaks-cli.git
cd whoisfreaks-cli
go build -o wf ./cmd/wf
```

## Authentication

[Sign up](https://whoisfreaks.com/signup) to get an API key, then either export it or pass it on each call:

```bash
export WHOISFREAKS_API_KEY="..."
wf whois live whoisfreaks.com --api-key "..."
```

No key is needed for `db status`, the snapshot `status` commands (`db ip-country status` and the like), and anything run with `--sample`.

## Usage

```
wf <group> <command> [argument] [flags]
```

Run `wf --help` for the groups, and add `--help` to any group or command to see its commands and flags. In a terminal, `wf`, `wf --help` and `wf --version` start with a WhoisFreaks banner; it is never printed when output is piped or redirected, and `NO_COLOR=1` turns its colours off. Every command is listed under [Commands](#commands).

```bash
wf whois live whoisfreaks.com
wf whois bulk --domains a.com,b.com
wf whois history whoisfreaks.com
wf whois reverse --email someone@example.com --mode mini --page 2
wf whois reverse --api-version 3.0 --email someone@example.com --includes all
wf whois reverse-count --keyword whoisfreaks
wf dns live whoisfreaks.com --type A,MX
wf dns history whoisfreaks.com --type A,MX --api-version 2.2
wf dns reverse 8.8.8.8 --type a
wf domain-availability check whoisfreaks.com --sug --count 5
wf ssl lookup whoisfreaks.com --chain
wf ip-reputation check 8.8.8.8 --api-version 1.0
wf signup-fraud check --email a@b.com --ip 1.2.3.4 --country US
wf account usage
wf db status
wf db threat-feed phishing download --date 2026-12-01 -o phishing.csv.gz
wf db threat-feed phishing stream --date 2026-12-01 --limit 100
wf db threat-feed phishing stream --sample
wf db newly gtld download --whois --date 2026-12-01
```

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
| `wf whois reverse` | 2.0, 3.0 | 2.0 |
| `wf dns history` | 2.0, 2.2, 2.3 | 2.3 |
| `wf dns reverse` | 2.1, 2.2, 2.3 | 2.3 |
| `wf ssl lookup` | 1.0, 2.0 | 2.0 |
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

## Commands

Every operation in the WhoisFreaks API, with the endpoints each command calls. Where a command has more than one API version, `--api-version` picks it and the default is marked. This list is generated from the spec, so it matches the commands in this release.

<!-- commands:start -->
### whois

WHOIS lookups (live, history, reverse).

| Command | What it does | Endpoints | API key |
|---|---|---|---|
| `wf whois live` | Live WHOIS for a domain | `GET /v2.0/whois/live` | Yes |
| `wf whois bulk` | Live WHOIS for up to 100 domains | `POST /v2.0/bulkwhois/live` | Yes |
| `wf whois history` | Historical WHOIS records of a domain | `GET /v2.0/whois/history` | Yes |
| `wf whois reverse` | Find domains by keyword, email, owner or company | `GET /v2.0/whois/reverse` (default)<br>`GET /v3.0/whois/reverse` | Yes |
| `wf whois reverse-count` | Count the domains a reverse WHOIS search would return | `GET /v2.0/whois/reverse/count` | Yes |

### dns

DNS lookups (live, history, reverse, bulk).

| Command | What it does | Endpoints | API key |
|---|---|---|---|
| `wf dns live` | Live DNS records of a domain or IP | `GET /v2.0/dns/live` | Yes |
| `wf dns history` | Historical DNS records of a domain | `GET /v2.0/dns/historical`<br>`GET /v2.2/dns/historical`<br>`GET /v2.3/dns/historical` (default) | Yes |
| `wf dns reverse` | Find domains whose DNS records hold a value | `GET /v2.1/dns/reverse`<br>`GET /v2.2/dns/reverse`<br>`GET /v2.3/dns/reverse` (default) | Yes |
| `wf dns bulk` | Live DNS records for many domains or IPs | `POST /v2.0/dns/bulk/live` | Yes |

### domain-availability

Check whether domains can be registered.

| Command | What it does | Endpoints | API key |
|---|---|---|---|
| `wf domain-availability check` | Check whether a domain is available | `GET /v2.0/domain/availability` | Yes |
| `wf domain-availability bulk` | Check up to 100 domains | `POST /v2.0/domain/availability` | Yes |

### typosquatting

Find look-alike domains and subdomains.

| Command | What it does | Endpoints | API key |
|---|---|---|---|
| `wf typosquatting domains` | Registered look-alike domains of a keyword | `GET /v3.0/domain/typos` | Yes |
| `wf typosquatting subdomains` | Look-alike subdomains of a keyword | `GET /v3.0/subdomains/typos` | Yes |

### ssl

SSL certificate lookups.

| Command | What it does | Endpoints | API key |
|---|---|---|---|
| `wf ssl lookup` | SSL certificate of a domain | `GET /v1.0/ssl/live`<br>`GET /v2.0/ssl/live` (default) | Yes |

### geolocation

IP geolocation.

| Command | What it does | Endpoints | API key |
|---|---|---|---|
| `wf geolocation lookup` | Geolocation of an IP | `GET /v1.0/geolocation` | Yes |
| `wf geolocation bulk` | Geolocation of up to 100 IPs | `POST /v1.0/geolocation` | Yes |

### subdomains

Subdomain lookups.

| Command | What it does | Endpoints | API key |
|---|---|---|---|
| `wf subdomains lookup` | Subdomains of a domain | `GET /v1.0/subdomains` | Yes |

### ip-reputation

IP reputation and security checks.

| Command | What it does | Endpoints | API key |
|---|---|---|---|
| `wf ip-reputation check` | Reputation and security data of an IP | `GET /v1.0/security`<br>`GET /v2.0/security` (default) | Yes |
| `wf ip-reputation bulk` | Reputation of up to 100 IPs | `POST /v1.0/security`<br>`POST /v2.0/security` (default) | Yes |

### domain-reputation

Domain reputation checks.

| Command | What it does | Endpoints | API key |
|---|---|---|---|
| `wf domain-reputation check` | Reputation of a domain | `GET /v1/domain/security` | Yes |

### signup-fraud

Score signups for fraud.

| Command | What it does | Endpoints | API key |
|---|---|---|---|
| `wf signup-fraud check` | Score a signup by email, IP and country | `POST /v1.0/signup/fraud` | Yes |

### contact-details

Emails, phones and faxes found for a domain.

| Command | What it does | Endpoints | API key |
|---|---|---|---|
| `wf contact-details lookup` | Contact details found for a domain | `GET /v1.0/contact-details` | Yes |

### asn-whois

ASN WHOIS lookups.

| Command | What it does | Endpoints | API key |
|---|---|---|---|
| `wf asn-whois lookup` | WHOIS of an ASN | `GET /v2.0/asn-whois` | Yes |

### ip-whois

IP WHOIS lookups.

| Command | What it does | Endpoints | API key |
|---|---|---|---|
| `wf ip-whois lookup` | WHOIS of an IP | `GET /v1.0/ip-whois` | Yes |

### account

Your WhoisFreaks account.

| Command | What it does | Endpoints | API key |
|---|---|---|---|
| `wf account usage` | Credits and subscription usage | `GET /v1.0/whoisapi/usage` | Yes |
| `wf account rotate-key` | Replace your API key with a new one | `GET /v1.0/api-key/rotate` | Yes |

### db

Download or stream WhoisFreaks databases.

| Command | What it does | Endpoints | API key |
|---|---|---|---|
| `wf db status` | Latest available date of every database file | `GET /v3.4/status` | No |
| `wf db newly gtld download` | Download the newly registered gTLD file | `GET /v3.1/download/domainer/gtld` | Yes |
| `wf db newly gtld json` | Newly registered gTLD domains as JSON | `GET /v3.1/domains/newly/gtld` | Yes |
| `wf db newly gtld stream` | Stream the newly registered gTLD file | `GET /v3.3/stream/domainer/gtld`<br>`GET /v3.3/stream/domainer/sample/gtld` with `--sample` | Yes, not with `--sample` |
| `wf db newly cctld download` | Download the newly registered ccTLD file | `GET /v3.1/download/domainer/cctld` | Yes |
| `wf db newly cctld json` | Newly registered ccTLD domains as JSON | `GET /v3.1/domains/newly/cctld` | Yes |
| `wf db newly cctld stream` | Stream the newly registered ccTLD file | `GET /v3.3/stream/domainer/cctld`<br>`GET /v3.3/stream/domainer/sample/cctld` with `--sample` | Yes, not with `--sample` |
| `wf db newly gtld-cleaned download` | Download the cleaned newly registered gTLD file | `GET /v3.1/download/domainer/gtld/cleaned` | Yes |
| `wf db newly gtld-cleaned stream` | Stream the cleaned newly registered gTLD file | `GET /v3.3/stream/domainer/gtld/cleaned`<br>`GET /v3.3/stream/domainer/sample/gtld/cleaned` with `--sample` | Yes, not with `--sample` |
| `wf db newly cctld-cleaned download` | Download the cleaned newly registered ccTLD file | `GET /v3.1/download/domainer/cctld/cleaned` | Yes |
| `wf db newly cctld-cleaned stream` | Stream the cleaned newly registered ccTLD file | `GET /v3.3/stream/domainer/cctld/cleaned`<br>`GET /v3.3/stream/domainer/sample/cctld/cleaned` with `--sample` | Yes, not with `--sample` |
| `wf db newly gtld-cleaned-email stream` | Stream newly registered gTLD domains with emails | `GET /v3.3/stream/domainer/gtld/cleaned/email` | Yes |
| `wf db newly gtld-cleaned-phone stream` | Stream newly registered gTLD domains with phones | `GET /v3.3/stream/domainer/gtld/cleaned/phone` | Yes |
| `wf db newly cctld-cleaned-email stream` | Stream newly registered ccTLD domains with emails | `GET /v3.3/stream/domainer/cctld/cleaned/email` | Yes |
| `wf db newly cctld-cleaned-phone stream` | Stream newly registered ccTLD domains with phones | `GET /v3.3/stream/domainer/cctld/cleaned/phone` | Yes |
| `wf db newly dns download` | Download DNS records of newly registered domains | `GET /v3.1/download/domainer/newly/dns` | Yes |
| `wf db expired download` | Download the expiring domains file | `GET /v3.1/download/domainer/expired` | Yes |
| `wf db expired stream` | Stream the expiring domains file | `GET /v3.3/stream/domainer/expired`<br>`GET /v3.3/stream/domainer/sample/expired` with `--sample` | Yes, not with `--sample` |
| `wf db expired-cleaned download` | Download the cleaned expiring domains file | `GET /v3.1/download/domainer/expired/cleaned` | Yes |
| `wf db expired-cleaned stream` | Stream the cleaned expiring domains file | `GET /v3.3/stream/domainer/expired/cleaned`<br>`GET /v3.3/stream/domainer/sample/expired/cleaned` with `--sample` | Yes, not with `--sample` |
| `wf db expired-cleaned-email stream` | Stream expiring domains with emails | `GET /v3.3/stream/domainer/expired/cleaned/email` | Yes |
| `wf db expired-cleaned-phone stream` | Stream expiring domains with phones | `GET /v3.3/stream/domainer/expired/cleaned/phone` | Yes |
| `wf db dropped download` | Download the dropped domains file | `GET /v3.1/download/domainer/dropped` | Yes |
| `wf db dropped json` | Dropped domains as JSON | `GET /v3.1/domains/dropped` | Yes |
| `wf db dropped stream` | Stream the dropped domains file | `GET /v3.3/stream/domainer/dropped`<br>`GET /v3.3/stream/domainer/sample/dropped` with `--sample` | Yes, not with `--sample` |
| `wf db dropped-backlinks download` | Download dropped domains with backlinks | `GET /v3.3/download/domainer/dropped/backlinks` | Yes |
| `wf db dropped-backlinks stream` | Stream dropped domains with backlinks | `GET /v3.3/stream/domainer/dropped/backlinks`<br>`GET /v3.3/stream/domainer/sample/dropped/backlinks` with `--sample` | Yes, not with `--sample` |
| `wf db whois daily download` | Download the daily WHOIS update | `GET /v3.3/download/dbupdate/daily/domains/whois` | Yes |
| `wf db whois weekly download` | Download the weekly WHOIS update | `GET /v3.3/download/dbupdate/weekly/domains/whois` | Yes |
| `wf db whois monthly download` | Download the monthly WHOIS update | `GET /v3.3/download/dbupdate/monthly/domains/whois` | Yes |
| `wf db dns daily download` | Download the daily DNS update | `GET /v3.2/download/dbupdate/daily/dns` | Yes |
| `wf db dns weekly download` | Download the weekly DNS update | `GET /v3.2/download/dbupdate/weekly/dns` | Yes |
| `wf db dns monthly download` | Download the monthly DNS update | `GET /v3.2/download/dbupdate/monthly/dns` | Yes |
| `wf db subdomains daily download` | Download the daily subdomain update | `GET /v3.2/download/dbupdate/daily/subdomains` | Yes |
| `wf db subdomains weekly download` | Download the weekly subdomain update | `GET /v3.2/download/dbupdate/weekly/subdomains` | Yes |
| `wf db subdomains monthly download` | Download the monthly subdomain update | `GET /v3.2/download/dbupdate/monthly/subdomains` | Yes |
| `wf db ip-country download` | Download the IP to country snapshot | `GET /v3.3/download/snapshot/ip/country` | Yes |
| `wf db ip-country status` | Available dates of the IP to country snapshot | `GET /v3.3/status/snapshot/ip/country` | No |
| `wf db ip-city download` | Download the IP to city snapshot | `GET /v3.3/download/snapshot/ip/city` | Yes |
| `wf db ip-city status` | Available dates of the IP to city snapshot | `GET /v3.3/status/snapshot/ip/city` | No |
| `wf db asn-whois download` | Download the ASN WHOIS snapshot | `GET /v3.3/download/snapshot/asn/whois` | Yes |
| `wf db asn-whois status` | Available dates of the ASN WHOIS snapshot | `GET /v3.3/status/snapshot/asn/whois` | No |
| `wf db ip-whois download` | Download the IP WHOIS snapshot | `GET /v3.3/download/snapshot/ip/whois` | Yes |
| `wf db ip-whois status` | Available dates of the IP WHOIS snapshot | `GET /v3.3/status/snapshot/ip/whois` | No |
| `wf db ip-security download` | Download the IP security snapshot | `GET /v3.3/download/snapshot/ip/security` | Yes |
| `wf db ip-security status` | Available dates of the IP security snapshot | `GET /v3.3/status/snapshot/ip/security` | No |
| `wf db threat-feed phishing download` | Download the phishing feed | `GET /v3.4/download/threat-feed/phishing`<br>`GET /v3.4/download/threat-feed/phishing/sample` with `--sample` | Yes, not with `--sample` |
| `wf db threat-feed phishing stream` | Stream the phishing feed | `GET /v3.4/stream/threat-feed/phishing`<br>`GET /v3.4/stream/threat-feed/phishing/sample` with `--sample` | Yes, not with `--sample` |
| `wf db threat-feed malware download` | Download the malware feed | `GET /v3.4/download/threat-feed/malware`<br>`GET /v3.4/download/threat-feed/malware/sample` with `--sample` | Yes, not with `--sample` |
| `wf db threat-feed malware stream` | Stream the malware feed | `GET /v3.4/stream/threat-feed/malware`<br>`GET /v3.4/stream/threat-feed/malware/sample` with `--sample` | Yes, not with `--sample` |
| `wf db threat-feed spam download` | Download the spam feed | `GET /v3.4/download/threat-feed/spam`<br>`GET /v3.4/download/threat-feed/spam/sample` with `--sample` | Yes, not with `--sample` |
| `wf db threat-feed spam stream` | Stream the spam feed | `GET /v3.4/stream/threat-feed/spam`<br>`GET /v3.4/stream/threat-feed/spam/sample` with `--sample` | Yes, not with `--sample` |
<!-- commands:end -->

## Old flags still work

Scripts written for the previous version call the `whoisfreaks` command, so it is still available. Install it next to `wf` with `go install github.com/WhoisFreaks/whoisfreaks-cli/cmd/whoisfreaks@latest`; it runs the same code. Old flags work with either name and behave as before: API errors and invalid flag combinations are printed to stdout (an API error exits 0), and a missing `WHOISFREAKS_API_KEY` stops with the old message on stderr.

| Old | Runs as |
|---|---|
| `-whois -live -domain D` | `wf whois live D` |
| `-whois -live -bulk -domains A,B` | `wf whois bulk --domains A,B` |
| `-whois -historical -domain D` | `wf whois history D` |
| `-whois -reverse -keyword/-email/-owner/-company V [-mini] [-page N]` | `wf whois reverse --keyword/--email/--owner/--company V [--mode mini] [--page N]` |
| `-dns -live -domain D -dnsType T` | `wf dns live D --type T` |
| `-dns -historical -domain D -dnsType T [-page N]` | `wf dns history D --type T --api-version 2.0 [--page N]` |
| `-dns -reverse -value V -dnsType T [-page N]` | `wf dns reverse V --type T --api-version 2.1 [--page N]` |
| `-domainAvailability -domain D [-sug] [-count N]` | `wf domain-availability check D [--sug] [--count N]` |
| `-domainAvailability -bulk -domains A,B` | `wf domain-availability bulk --domains A,B` |
| `-ssl -live -domain D [-chain] [-raw]` | `wf ssl lookup D --api-version 1.0 [--chain] [--raw-cert]` |

The old commands called the retired v1.0 endpoints. They now call the oldest version still in service, so some field names in the responses differ.

The Go packages in this repository (`whois`, `dns`, `ssl`, `domainavailability`, `modal`) have been removed. Use [whoisfreaks-go](https://github.com/WhoisFreaks/whoisfreaks-go) in Go code.

## Development

The commands in `internal/cli/zz_generated.go` are generated from the spec in the pinned whoisfreaks-go module and from `internal/gen/commands.yaml`. After bumping whoisfreaks-go in `go.mod`, regenerate:

```bash
go run ./internal/gen
```

It also rewrites the command list under [Commands](#commands), between the `commands:start` and `commands:end` markers. The generator fails if a spec operation is missing from `commands.yaml` or if the file names one that no longer exists.
