package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

var legacyModes = map[string]bool{"whois": true, "dns": true, "domainAvailability": true, "ssl": true}

var legacyNames = map[string]bool{
	"live": true, "historical": true, "reverse": true, "mini": true, "bulk": true, "sug": true,
	"chain": true, "count": true, "domain": true, "domains": true, "company": true, "keyword": true,
	"owner": true, "email": true, "dnsType": true, "value": true, "page": true,
}

func flagName(arg string) string {
	if !strings.HasPrefix(arg, "-") {
		return ""
	}
	name := strings.TrimPrefix(strings.TrimPrefix(arg, "-"), "-")
	if i := strings.IndexByte(name, '='); i >= 0 {
		name = name[:i]
	}
	return name
}

func isLegacy(args []string) bool {
	if len(args) == 0 || !strings.HasPrefix(args[0], "-") {
		return false
	}
	i := 0
	for i < len(args) {
		switch flagName(args[i]) {
		case "api-key", "base-url":
			if strings.Contains(args[i], "=") {
				i++
			} else {
				i += 2
			}
			continue
		case "raw":
			i++
			continue
		}
		break
	}
	if i < len(args) && !strings.HasPrefix(args[i], "-") {
		return false
	}
	if legacyNames[flagName(args[0])] {
		return true
	}
	for _, a := range args {
		if a == "--" {
			break
		}
		if legacyModes[flagName(a)] {
			return true
		}
	}
	return false
}

func runLegacy(args []string, stdout, stderr io.Writer, stdin io.Reader) int {
	fs := flag.NewFlagSet(os.Args[0], flag.ContinueOnError)
	fs.SetOutput(stderr)
	whoisPtr := fs.Bool("whois", false, "For specifying a whois query. With this flag you must choose a flag from -live -historical -reverse")
	dnsPtr := fs.Bool("dns", false, "For specifying a dns query. With this flag you must choose a flag from -live -historical -reverse")
	domainAvailabilityPtr := fs.Bool("domainAvailability", false, "For specifying a domain Availability query. With this flag you can also choose the bulk query by mentioning -bulk.")
	sslPtr := fs.Bool("ssl", false, "For specifying a ssl certificate extraction query. With this flag you can choose -live for performing a live query.")
	livePtr := fs.Bool("live", false, "For specifying a live query.")
	historicalPtr := fs.Bool("historical", false, "For specifying a historical query.")
	reversePtr := fs.Bool("reverse", false, "For specifying a reverse query.")
	mini := fs.Bool("mini", false, "Used for getting mini whois Responses that contains fewer fields. It is only useful with -whois -reverse.")
	bulk := fs.Bool("bulk", false, "For specifying a bulk query. With this flag you can use -domains and pass multiple domains with comma Separated policy.")
	sug := fs.Bool("sug", false, "For activating the suggestions during performing domain Availability query")
	chain := fs.Bool("chain", false, "For specifying chain certificate extraction. This flag is compatible with -ssl -live.")
	raw := fs.Bool("raw", false, "For specifying raw certificate extraction. This flag is compatible with -ssl -live.")
	count := fs.String("count", "", "for specifying the number of suggestions, useful with historical query when suggestions are activated.")
	domain := fs.String("domain", "", "Domain Name for which you need to get whois Information. Only for live and historical query.")
	domains := fs.String("domains", "", "Domain Names for bulk query. Only for live Whois and Domain Availability query. Must be used with -bulk flag.")
	company := fs.String("company", "", "Company Name for which you need to get whois Information. Only with reverse whois query.")
	keyword := fs.String("keyword", "", "Keyword for which you need to get whois Information. Only with reverse whois query.")
	owner := fs.String("owner", "", "Owner Name for which you need to get whois Information. Only with reverse whois query.")
	email := fs.String("email", "", "Email for which you need to get whois Information. Only with reverse whois query.")
	dnsType := fs.String("dnsType", "", "Dns Record type for which you need to get DNS Information. use 'all' for retrieving all types of records. Must be used with dns query of any type.")
	value := fs.String("value", "", "Value of record type for which you need to get DNS Information. e.g. 8.8.8.8 for ARecord. Must be used with reverse dns query.")
	page := fs.String("page", "", "Required Page Number. Each page contains 100 records. Useful with reverse and historical queries when there are a lot of records.")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	apiKey, present := os.LookupEnv("WHOISFREAKS_API_KEY")
	if !present {
		log.New(stderr, "", log.LstdFlags).Print("Are you sure you've set 'WHOISFREAKS_API_KEY' environmental variable? Because it's current value is: " + apiKey)
		return 1
	}
	if !*whoisPtr && !*dnsPtr && !*domainAvailabilityPtr && !*sslPtr {
		fmt.Fprintln(stdout, "You must use one of the following as per your need;\n"+
			"    -whois to perform a Whois Lookup.\n    -dns to perform a DNS lookup.\n    -domainavailability to perform a Domain Availability lookup.\n"+
			"    -ssl to perform a SSL Lookup")
		return 1
	}
	if *whoisPtr && !(*livePtr || *historicalPtr || *reversePtr) {
		fmt.Fprintln(stdout, "For whois query, specify at least one of the following;\n"+
			"    -live to perform live query. \n    -historical to perform historical query.\n    -reverse to perform a reverse query.")
		return 1
	}
	if *dnsPtr && !(*livePtr || *historicalPtr || *reversePtr) {
		fmt.Fprintln(stdout, "For dns query, specify at least one of the following;\n"+
			"    -live to perform live query. \n    -historical to perform historical query.\n    -reverse to perform a reverse query.")
		return 1
	}
	if *sslPtr && !*livePtr {
		fmt.Fprintln(stdout, "For ssl query, specify following:\n"+
			"    -live to perform live query")
		return 1
	}

	var next []string
	withPage := func(a []string) []string {
		if *page != "" {
			a = append(a, "--page="+*page)
		}
		return a
	}
	switch {
	case *whoisPtr && *livePtr && *bulk:
		next = []string{"whois", "bulk", "--domains=" + *domains}
	case *whoisPtr && *livePtr:
		next = []string{"whois", "live", "--domain-name=" + *domain}
	case *whoisPtr && *historicalPtr:
		next = []string{"whois", "history", "--domain-name=" + *domain}
	case *whoisPtr:
		next = []string{"whois", "reverse", "--api-version=2.0"}
		switch {
		case *keyword != "":
			next = append(next, "--keyword="+*keyword)
		case *email != "":
			next = append(next, "--email="+*email)
		case *company != "":
			next = append(next, "--company="+*company)
		case *owner != "":
			next = append(next, "--owner="+*owner)
		}
		next = withPage(next)
		if *mini {
			next = append(next, "--mode=mini")
		}
	case *dnsPtr && *livePtr:
		next = []string{"dns", "live", "--domain-name=" + *domain, "--type=" + *dnsType}
	case *dnsPtr && *historicalPtr:
		next = withPage([]string{"dns", "history", "--api-version=2.0", "--domain-name=" + *domain, "--type=" + *dnsType})
	case *dnsPtr:
		next = withPage([]string{"dns", "reverse", "--api-version=2.1", "--value=" + *value, "--type=" + *dnsType})
	case *domainAvailabilityPtr && *bulk:
		next = []string{"domain-availability", "bulk", "--domains=" + *domains}
	case *domainAvailabilityPtr && *sug:
		next = []string{"domain-availability", "check", "--domain=" + *domain, "--sug"}
		if *count != "" {
			next = append(next, "--count="+*count)
		}
	case *domainAvailabilityPtr:
		next = []string{"domain-availability", "check", "--domain=" + *domain}
	default:
		next = []string{"ssl", "lookup", "--api-version=1.0", "--domain-name=" + *domain}
		if *chain {
			next = append(next, "--chain")
		}
		if *raw {
			next = append(next, "--ssl-raw")
		}
	}
	e := &Env{Stdout: stdout, Stderr: stderr, Stdin: stdin, Legacy: true, APIKey: apiKey}
	return e.execute(next)
}
