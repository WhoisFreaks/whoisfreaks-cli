package cli

import (
	"github.com/WhoisFreaks/whoisfreaks-go"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

func addGenerated(root *cobra.Command, e *Env) {
	nodes := map[string]*cobra.Command{"": root}
	group := func(key, parent, use, short string) {
		c := &cobra.Command{Use: use, Short: short, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() }}
		nodes[parent].AddCommand(c)
		nodes[key] = c
	}
	group("account", "", "account", "Your WhoisFreaks account")
	group("asn-whois", "", "asn-whois", "ASN WHOIS lookups")
	group("contact-details", "", "contact-details", "Emails, phones and faxes found for a domain")
	group("db", "", "db", "Download or stream WhoisFreaks databases")
	group("dns", "", "dns", "DNS lookups (live, history, reverse, bulk)")
	group("domain-availability", "", "domain-availability", "Check whether domains can be registered")
	group("domain-reputation", "", "domain-reputation", "Domain reputation checks")
	group("geolocation", "", "geolocation", "IP geolocation")
	group("ip-reputation", "", "ip-reputation", "IP reputation and security checks")
	group("ip-whois", "", "ip-whois", "IP WHOIS lookups")
	group("signup-fraud", "", "signup-fraud", "Score signups for fraud")
	group("ssl", "", "ssl", "SSL certificate lookups")
	group("subdomains", "", "subdomains", "Subdomain lookups")
	group("typosquatting", "", "typosquatting", "Find look-alike domains and subdomains")
	group("whois", "", "whois", "WHOIS lookups (live, history, reverse)")
	group("db asn-whois", "db", "asn-whois", "ASN WHOIS database")
	group("db dns", "db", "dns", "DNS database updates")
	group("db dropped", "db", "dropped", "Dropped domains")
	group("db dropped-backlinks", "db", "dropped-backlinks", "Dropped domains with backlinks")
	group("db expired", "db", "expired", "Expiring domains")
	group("db expired-cleaned", "db", "expired-cleaned", "Expiring domains, cleaned")
	group("db expired-cleaned-email", "db", "expired-cleaned-email", "Expiring domains with emails")
	group("db expired-cleaned-phone", "db", "expired-cleaned-phone", "Expiring domains with phones")
	group("db ip-city", "db", "ip-city", "IP to city database")
	group("db ip-country", "db", "ip-country", "IP to country database")
	group("db ip-security", "db", "ip-security", "IP security database")
	group("db ip-whois", "db", "ip-whois", "IP WHOIS database")
	group("db newly", "db", "newly", "Newly registered domains")
	group("db subdomains", "db", "subdomains", "Subdomain database updates")
	group("db threat-feed", "db", "threat-feed", "Threat feeds")
	group("db whois", "db", "whois", "WHOIS database updates")
	group("db dns daily", "db dns", "daily", "Daily DNS database update")
	group("db dns monthly", "db dns", "monthly", "Monthly DNS database update")
	group("db dns weekly", "db dns", "weekly", "Weekly DNS database update")
	group("db newly cctld", "db newly", "cctld", "Newly registered ccTLD domains")
	group("db newly cctld-cleaned", "db newly", "cctld-cleaned", "Newly registered ccTLD domains, cleaned")
	group("db newly cctld-cleaned-email", "db newly", "cctld-cleaned-email", "Newly registered ccTLD domains with emails")
	group("db newly cctld-cleaned-phone", "db newly", "cctld-cleaned-phone", "Newly registered ccTLD domains with phones")
	group("db newly dns", "db newly", "dns", "DNS records of newly registered domains")
	group("db newly gtld", "db newly", "gtld", "Newly registered gTLD domains")
	group("db newly gtld-cleaned", "db newly", "gtld-cleaned", "Newly registered gTLD domains, cleaned")
	group("db newly gtld-cleaned-email", "db newly", "gtld-cleaned-email", "Newly registered gTLD domains with emails")
	group("db newly gtld-cleaned-phone", "db newly", "gtld-cleaned-phone", "Newly registered gTLD domains with phones")
	group("db subdomains daily", "db subdomains", "daily", "Daily subdomain database update")
	group("db subdomains monthly", "db subdomains", "monthly", "Monthly subdomain database update")
	group("db subdomains weekly", "db subdomains", "weekly", "Weekly subdomain database update")
	group("db threat-feed malware", "db threat-feed", "malware", "Malware threat feed")
	group("db threat-feed phishing", "db threat-feed", "phishing", "Phishing threat feed")
	group("db threat-feed spam", "db threat-feed", "spam", "Spam threat feed")
	group("db whois daily", "db whois", "daily", "Daily WHOIS database update")
	group("db whois monthly", "db whois", "monthly", "Monthly WHOIS database update")
	group("db whois weekly", "db whois", "weekly", "Weekly WHOIS database update")
	nodes["account"].AddCommand(cmdAccountRotateKey(e))
	nodes["account"].AddCommand(cmdAccountUsage(e))
	nodes["asn-whois"].AddCommand(cmdAsnWhoisLookup(e))
	nodes["contact-details"].AddCommand(cmdContactDetailsLookup(e))
	nodes["db asn-whois"].AddCommand(cmdDbAsnWhoisDownload(e))
	nodes["db asn-whois"].AddCommand(cmdDbAsnWhoisStatus(e))
	nodes["db dns daily"].AddCommand(cmdDbDnsDailyDownload(e))
	nodes["db dns monthly"].AddCommand(cmdDbDnsMonthlyDownload(e))
	nodes["db dns weekly"].AddCommand(cmdDbDnsWeeklyDownload(e))
	nodes["db dropped"].AddCommand(cmdDbDroppedDownload(e))
	nodes["db dropped"].AddCommand(cmdDbDroppedJson(e))
	nodes["db dropped"].AddCommand(cmdDbDroppedStream(e))
	nodes["db dropped-backlinks"].AddCommand(cmdDbDroppedBacklinksDownload(e))
	nodes["db dropped-backlinks"].AddCommand(cmdDbDroppedBacklinksStream(e))
	nodes["db expired"].AddCommand(cmdDbExpiredDownload(e))
	nodes["db expired"].AddCommand(cmdDbExpiredStream(e))
	nodes["db expired-cleaned"].AddCommand(cmdDbExpiredCleanedDownload(e))
	nodes["db expired-cleaned"].AddCommand(cmdDbExpiredCleanedStream(e))
	nodes["db expired-cleaned-email"].AddCommand(cmdDbExpiredCleanedEmailStream(e))
	nodes["db expired-cleaned-phone"].AddCommand(cmdDbExpiredCleanedPhoneStream(e))
	nodes["db ip-city"].AddCommand(cmdDbIpCityDownload(e))
	nodes["db ip-city"].AddCommand(cmdDbIpCityStatus(e))
	nodes["db ip-country"].AddCommand(cmdDbIpCountryDownload(e))
	nodes["db ip-country"].AddCommand(cmdDbIpCountryStatus(e))
	nodes["db ip-security"].AddCommand(cmdDbIpSecurityDownload(e))
	nodes["db ip-security"].AddCommand(cmdDbIpSecurityStatus(e))
	nodes["db ip-whois"].AddCommand(cmdDbIpWhoisDownload(e))
	nodes["db ip-whois"].AddCommand(cmdDbIpWhoisStatus(e))
	nodes["db newly cctld"].AddCommand(cmdDbNewlyCctldDownload(e))
	nodes["db newly cctld"].AddCommand(cmdDbNewlyCctldJson(e))
	nodes["db newly cctld"].AddCommand(cmdDbNewlyCctldStream(e))
	nodes["db newly cctld-cleaned"].AddCommand(cmdDbNewlyCctldCleanedDownload(e))
	nodes["db newly cctld-cleaned"].AddCommand(cmdDbNewlyCctldCleanedStream(e))
	nodes["db newly cctld-cleaned-email"].AddCommand(cmdDbNewlyCctldCleanedEmailStream(e))
	nodes["db newly cctld-cleaned-phone"].AddCommand(cmdDbNewlyCctldCleanedPhoneStream(e))
	nodes["db newly dns"].AddCommand(cmdDbNewlyDnsDownload(e))
	nodes["db newly gtld"].AddCommand(cmdDbNewlyGtldDownload(e))
	nodes["db newly gtld"].AddCommand(cmdDbNewlyGtldJson(e))
	nodes["db newly gtld"].AddCommand(cmdDbNewlyGtldStream(e))
	nodes["db newly gtld-cleaned"].AddCommand(cmdDbNewlyGtldCleanedDownload(e))
	nodes["db newly gtld-cleaned"].AddCommand(cmdDbNewlyGtldCleanedStream(e))
	nodes["db newly gtld-cleaned-email"].AddCommand(cmdDbNewlyGtldCleanedEmailStream(e))
	nodes["db newly gtld-cleaned-phone"].AddCommand(cmdDbNewlyGtldCleanedPhoneStream(e))
	nodes["db"].AddCommand(cmdDbStatus(e))
	nodes["db subdomains daily"].AddCommand(cmdDbSubdomainsDailyDownload(e))
	nodes["db subdomains monthly"].AddCommand(cmdDbSubdomainsMonthlyDownload(e))
	nodes["db subdomains weekly"].AddCommand(cmdDbSubdomainsWeeklyDownload(e))
	nodes["db threat-feed malware"].AddCommand(cmdDbThreatFeedMalwareDownload(e))
	nodes["db threat-feed malware"].AddCommand(cmdDbThreatFeedMalwareStream(e))
	nodes["db threat-feed phishing"].AddCommand(cmdDbThreatFeedPhishingDownload(e))
	nodes["db threat-feed phishing"].AddCommand(cmdDbThreatFeedPhishingStream(e))
	nodes["db threat-feed spam"].AddCommand(cmdDbThreatFeedSpamDownload(e))
	nodes["db threat-feed spam"].AddCommand(cmdDbThreatFeedSpamStream(e))
	nodes["db whois daily"].AddCommand(cmdDbWhoisDailyDownload(e))
	nodes["db whois monthly"].AddCommand(cmdDbWhoisMonthlyDownload(e))
	nodes["db whois weekly"].AddCommand(cmdDbWhoisWeeklyDownload(e))
	nodes["dns"].AddCommand(cmdDnsBulk(e))
	nodes["dns"].AddCommand(cmdDnsHistory(e))
	nodes["dns"].AddCommand(cmdDnsLive(e))
	nodes["dns"].AddCommand(cmdDnsReverse(e))
	nodes["domain-availability"].AddCommand(cmdDomainAvailabilityBulk(e))
	nodes["domain-availability"].AddCommand(cmdDomainAvailabilityCheck(e))
	nodes["domain-reputation"].AddCommand(cmdDomainReputationCheck(e))
	nodes["geolocation"].AddCommand(cmdGeolocationBulk(e))
	nodes["geolocation"].AddCommand(cmdGeolocationLookup(e))
	nodes["ip-reputation"].AddCommand(cmdIpReputationBulk(e))
	nodes["ip-reputation"].AddCommand(cmdIpReputationCheck(e))
	nodes["ip-whois"].AddCommand(cmdIpWhoisLookup(e))
	nodes["signup-fraud"].AddCommand(cmdSignupFraudCheck(e))
	nodes["ssl"].AddCommand(cmdSslLookup(e))
	nodes["subdomains"].AddCommand(cmdSubdomainsLookup(e))
	nodes["typosquatting"].AddCommand(cmdTyposquattingDomains(e))
	nodes["typosquatting"].AddCommand(cmdTyposquattingSubdomains(e))
	nodes["whois"].AddCommand(cmdWhoisBulk(e))
	nodes["whois"].AddCommand(cmdWhoisHistory(e))
	nodes["whois"].AddCommand(cmdWhoisLive(e))
	nodes["whois"].AddCommand(cmdWhoisReverse(e))
	nodes["whois"].AddCommand(cmdWhoisReverseCount(e))
}
func cmdAccountRotateKey(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{}
	c := &cobra.Command{
		Use:   "rotate-key",
		Short: "Replace your API key with a new one",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			if !yes {
				return usagef("this rotates your API key and the current key stops working; re-run with --yes")
			}
			v, err := pickVariant(cmd, []string{"1.0"}, "1.0", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "1.0"}:
				r := e.Client().AccountAPI.RotateApiKey(e.Ctx(cmd))
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.BoolVar(&yes, "yes", false, "Confirm the action")
	return c
}
func cmdAccountUsage(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{}
	c := &cobra.Command{
		Use:   "usage",
		Short: "Credits and subscription usage",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"1.0"}, "1.0", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "1.0"}:
				r := e.Client().AccountAPI.AccountUsage(e.Ctx(cmd))
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	return c
}
func cmdAsnWhoisLookup(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pAsn       string
		pFormat    string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"asn":    {Variant{Version: "2.0"}},
		"format": {Variant{Version: "2.0"}},
	}
	c := &cobra.Command{
		Use:   "lookup [asn]",
		Short: "WHOIS of an ASN",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			if len(args) == 1 {
				if fl.Changed("asn") {
					return usagef("give the asn either as an argument or with --asn, not both")
				}
				pAsn = args[0]
				set["asn"] = true
			}
			v, err := pickVariant(cmd, []string{"2.0"}, "2.0", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "2.0"}:
				if !changed("asn") {
					return usagef("--asn is required")
				}
				r := e.Client().ASNWHOISAPI.AsnWhois(e.Ctx(cmd))
				r = r.Asn(pAsn)
				if changed("format") {
					r = r.Format(pFormat)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVar(&pAsn, "asn", "", "(required)")
	fs.StringVar(&pFormat, "format", "json", "[json|xml]")
	return c
}
func cmdContactDetailsLookup(e *Env) *cobra.Command {
	var (
		apiVersion  string
		sample      bool
		output      string
		file        string
		yes         bool
		pDomainName string
		pPage       int32
		pType       string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"domain-name": {Variant{Version: "1.0"}},
		"page":        {Variant{Version: "1.0"}},
		"type":        {Variant{Version: "1.0"}},
	}
	c := &cobra.Command{
		Use:   "lookup [domain-name]",
		Short: "Contact details found for a domain",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			if len(args) == 1 {
				if fl.Changed("domain-name") {
					return usagef("give the domain-name either as an argument or with --domain-name, not both")
				}
				pDomainName = args[0]
				set["domain-name"] = true
			}
			v, err := pickVariant(cmd, []string{"1.0"}, "1.0", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "1.0"}:
				if !changed("domain-name") {
					return usagef("--domain-name is required")
				}
				r := e.Client().ContactDetailsAPI.ContactDetails(e.Ctx(cmd))
				r = r.DomainName(pDomainName)
				if changed("type") {
					r = r.Type_(pType)
				}
				if changed("page") {
					r = r.Page(pPage)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVar(&pDomainName, "domain-name", "", "The website to look up, e.g. cloudflare.com or shop.example.com. A full URL and internationalized names are accepted too. A leading www. is removed, so www.example.com and example.com return the same record; any other subdomain is looked up as its own record. (alias --domain) (required)")
	fs.Int32Var(&pPage, "page", 1, "Page number, starting at 1. Each page holds up to 100 contacts.")
	fs.StringVar(&pType, "type", "", "Returns only that type (any case), best first, with only that type's total. Leave it out to get all three types in one list, with a total for each. [email|phone|fax]")
	fs.SetNormalizeFunc(func(_ *pflag.FlagSet, name string) pflag.NormalizedName {
		switch name {
		case "domain":
			return "domain-name"
		}
		return pflag.NormalizedName(name)
	})
	return c
}
func cmdDbAsnWhoisDownload(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date": {Variant{Version: "3.3"}},
	}
	c := &cobra.Command{
		Use:   "download",
		Short: "Download the ASN WHOIS snapshot",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.3"}, "3.3", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.3"}:
				if !changed("date") {
					return usagef("--date is required")
				}
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesASNWHOISAPI.DbAsnWhois(e.Ctx(cmd))
				r = r.Date(pDate)
				rb, resp, err := r.ExecuteStream()
				fb := "asn-whois"
				if changed("date") {
					fb += "-" + pDate
				}
				return e.Download(rb, resp, err, output, fb)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVarP(&output, "output", "o", "", "File to write (- for stdout); default: the file name the server sends")
	fs.StringVar(&pDate, "date", "", "(required)")
	return c
}
func cmdDbAsnWhoisStatus(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{}
	c := &cobra.Command{
		Use:   "status",
		Short: "Available dates of the ASN WHOIS snapshot",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.3"}, "3.3", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.3"}:
				r := e.Client().DatabasesASNWHOISAPI.DbAsnWhoisStatus(e.Ctx(cmd))
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	return c
}
func cmdDbDnsDailyDownload(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date": {Variant{Version: "3.2"}},
	}
	c := &cobra.Command{
		Use:   "download",
		Short: "Download the daily DNS update",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.2"}, "3.2", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.2"}:
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesDNSAPI.DbDnsDaily(e.Ctx(cmd))
				if changed("date") {
					r = r.Date(pDate)
				}
				rb, resp, err := r.ExecuteStream()
				fb := "dns-daily"
				if changed("date") {
					fb += "-" + pDate
				}
				return e.Download(rb, resp, err, output, fb)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVarP(&output, "output", "o", "", "File to write (- for stdout); default: the file name the server sends")
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd; omit for latest")
	return c
}
func cmdDbDnsMonthlyDownload(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date": {Variant{Version: "3.2"}},
	}
	c := &cobra.Command{
		Use:   "download",
		Short: "Download the monthly DNS update",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.2"}, "3.2", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.2"}:
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesDNSAPI.DbDnsMonthly(e.Ctx(cmd))
				if changed("date") {
					r = r.Date(pDate)
				}
				rb, resp, err := r.ExecuteStream()
				fb := "dns-monthly"
				if changed("date") {
					fb += "-" + pDate
				}
				return e.Download(rb, resp, err, output, fb)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVarP(&output, "output", "o", "", "File to write (- for stdout); default: the file name the server sends")
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd; omit for latest")
	return c
}
func cmdDbDnsWeeklyDownload(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date": {Variant{Version: "3.2"}},
	}
	c := &cobra.Command{
		Use:   "download",
		Short: "Download the weekly DNS update",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.2"}, "3.2", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.2"}:
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesDNSAPI.DbDnsWeekly(e.Ctx(cmd))
				if changed("date") {
					r = r.Date(pDate)
				}
				rb, resp, err := r.ExecuteStream()
				fb := "dns-weekly"
				if changed("date") {
					fb += "-" + pDate
				}
				return e.Download(rb, resp, err, output, fb)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVarP(&output, "output", "o", "", "File to write (- for stdout); default: the file name the server sends")
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd; omit for latest")
	return c
}
func cmdDbDroppedDownload(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
		pWhois     bool
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date":  {Variant{Version: "3.1"}},
		"whois": {Variant{Version: "3.1"}},
	}
	c := &cobra.Command{
		Use:   "download",
		Short: "Download the dropped domains file",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.1"}, "3.1", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.1"}:
				if !changed("whois") {
					return usagef("--whois is required")
				}
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesExpiringDroppedAPI.DbDropped(e.Ctx(cmd))
				r = r.Whois(pWhois)
				if changed("date") {
					r = r.Date(pDate)
				}
				rb, resp, err := r.ExecuteStream()
				fb := "dropped"
				if changed("date") {
					fb += "-" + pDate
				}
				return e.Download(rb, resp, err, output, fb)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVarP(&output, "output", "o", "", "File to write (- for stdout); default: the file name the server sends")
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd; omit for latest")
	fs.BoolVar(&pWhois, "whois", false, "(required)")
	return c
}
func cmdDbDroppedJson(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
		pTlds      string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date": {Variant{Version: "3.1"}},
		"tlds": {Variant{Version: "3.1"}},
	}
	c := &cobra.Command{
		Use:   "json",
		Short: "Dropped domains as JSON",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.1"}, "3.1", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.1"}:
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesExpiringDroppedAPI.DbDroppedJson(e.Ctx(cmd))
				if changed("date") {
					r = r.Date(pDate)
				}
				if changed("tlds") {
					r = r.Tlds(pTlds)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd; omit for latest")
	fs.StringVar(&pTlds, "tlds", "", "")
	return c
}
func cmdDbDroppedStream(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
		pLimit     int64
		pOffset    int64
		pWhois     bool
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date":   {Variant{Version: "3.3"}},
		"limit":  {Variant{Version: "3.3"}, Variant{Version: "3.3", Sample: true}},
		"offset": {Variant{Version: "3.3"}, Variant{Version: "3.3", Sample: true}},
		"whois":  {Variant{Version: "3.3"}, Variant{Version: "3.3", Sample: true}},
	}
	c := &cobra.Command{
		Use:   "stream",
		Short: "Stream the dropped domains file",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.3"}, "3.3", true)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.3"}:
				if !changed("date") {
					return usagef("--date is required")
				}
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesStreamingAPI.StreamDomainerDropped(e.Ctx(cmd))
				r = r.Date(pDate)
				if changed("whois") {
					r = r.Whois(pWhois)
				}
				if changed("offset") {
					r = r.Offset(pOffset)
				}
				if changed("limit") {
					r = r.Limit(pLimit)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Stream(rb, resp, err)
			case Variant{Version: "3.3", Sample: true}:
				r := e.Client().DatabasesStreamingAPI.StreamDomainerDroppedSample(e.Ctx(cmd))
				if changed("whois") {
					r = r.Whois(pWhois)
				}
				if changed("offset") {
					r = r.Offset(pOffset)
				}
				if changed("limit") {
					r = r.Limit(pLimit)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Stream(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.BoolVar(&sample, "sample", false, "Get the sample data instead of the full file")
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd. Streaming always requires a date, unlike the download endpoints. (required without --sample)")
	fs.Int64Var(&pLimit, "limit", 0, "Maximum data rows to return. Omit for the whole file. limit=0 returns the header row on its own.")
	fs.Int64Var(&pOffset, "offset", 0, "Data rows to skip from the start of the file. The header row is never counted. Rows are skipped by reading forward, so a large offset costs more than a small one.")
	fs.BoolVar(&pWhois, "whois", false, "true streams the full WHOIS record per domain with a CSV header row; false streams only the domain names, one per line and with no header. The cleaned file types exist only in the WHOIS form, so pass true for those.")
	return c
}
func cmdDbDroppedBacklinksDownload(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
		pWhois     bool
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date":  {Variant{Version: "3.3"}},
		"whois": {Variant{Version: "3.3"}},
	}
	c := &cobra.Command{
		Use:   "download",
		Short: "Download dropped domains with backlinks",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.3"}, "3.3", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.3"}:
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesExpiringDroppedAPI.DbDroppedBacklinks(e.Ctx(cmd))
				if changed("whois") {
					r = r.Whois(pWhois)
				}
				if changed("date") {
					r = r.Date(pDate)
				}
				rb, resp, err := r.ExecuteStream()
				fb := "dropped-backlinks"
				if changed("date") {
					fb += "-" + pDate
				}
				return e.Download(rb, resp, err, output, fb)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVarP(&output, "output", "o", "", "File to write (- for stdout); default: the file name the server sends")
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd; omit for latest")
	fs.BoolVar(&pWhois, "whois", false, "")
	return c
}
func cmdDbDroppedBacklinksStream(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
		pLimit     int64
		pOffset    int64
		pWhois     bool
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date":   {Variant{Version: "3.3"}},
		"limit":  {Variant{Version: "3.3"}, Variant{Version: "3.3", Sample: true}},
		"offset": {Variant{Version: "3.3"}, Variant{Version: "3.3", Sample: true}},
		"whois":  {Variant{Version: "3.3"}, Variant{Version: "3.3", Sample: true}},
	}
	c := &cobra.Command{
		Use:   "stream",
		Short: "Stream dropped domains with backlinks",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.3"}, "3.3", true)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.3"}:
				if !changed("date") {
					return usagef("--date is required")
				}
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesStreamingAPI.StreamDomainerDroppedBacklinks(e.Ctx(cmd))
				r = r.Date(pDate)
				if changed("whois") {
					r = r.Whois(pWhois)
				}
				if changed("offset") {
					r = r.Offset(pOffset)
				}
				if changed("limit") {
					r = r.Limit(pLimit)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Stream(rb, resp, err)
			case Variant{Version: "3.3", Sample: true}:
				r := e.Client().DatabasesStreamingAPI.StreamDomainerDroppedBacklinksSample(e.Ctx(cmd))
				if changed("whois") {
					r = r.Whois(pWhois)
				}
				if changed("offset") {
					r = r.Offset(pOffset)
				}
				if changed("limit") {
					r = r.Limit(pLimit)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Stream(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.BoolVar(&sample, "sample", false, "Get the sample data instead of the full file")
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd. Streaming always requires a date, unlike the download endpoints. (required without --sample)")
	fs.Int64Var(&pLimit, "limit", 0, "Maximum data rows to return. Omit for the whole file. limit=0 returns the header row on its own.")
	fs.Int64Var(&pOffset, "offset", 0, "Data rows to skip from the start of the file. The header row is never counted. Rows are skipped by reading forward, so a large offset costs more than a small one.")
	fs.BoolVar(&pWhois, "whois", false, "true streams the full WHOIS record per domain with a CSV header row; false streams only the domain names, one per line and with no header. The cleaned file types exist only in the WHOIS form, so pass true for those.")
	return c
}
func cmdDbExpiredDownload(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
		pWhois     bool
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date":  {Variant{Version: "3.1"}},
		"whois": {Variant{Version: "3.1"}},
	}
	c := &cobra.Command{
		Use:   "download",
		Short: "Download the expiring domains file",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.1"}, "3.1", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.1"}:
				if !changed("whois") {
					return usagef("--whois is required")
				}
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesExpiringDroppedAPI.DbExpired(e.Ctx(cmd))
				r = r.Whois(pWhois)
				if changed("date") {
					r = r.Date(pDate)
				}
				rb, resp, err := r.ExecuteStream()
				fb := "expired"
				if changed("date") {
					fb += "-" + pDate
				}
				return e.Download(rb, resp, err, output, fb)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVarP(&output, "output", "o", "", "File to write (- for stdout); default: the file name the server sends")
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd; omit for latest")
	fs.BoolVar(&pWhois, "whois", false, "(required)")
	return c
}
func cmdDbExpiredStream(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
		pLimit     int64
		pOffset    int64
		pWhois     bool
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date":   {Variant{Version: "3.3"}},
		"limit":  {Variant{Version: "3.3"}, Variant{Version: "3.3", Sample: true}},
		"offset": {Variant{Version: "3.3"}, Variant{Version: "3.3", Sample: true}},
		"whois":  {Variant{Version: "3.3"}, Variant{Version: "3.3", Sample: true}},
	}
	c := &cobra.Command{
		Use:   "stream",
		Short: "Stream the expiring domains file",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.3"}, "3.3", true)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.3"}:
				if !changed("date") {
					return usagef("--date is required")
				}
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesStreamingAPI.StreamDomainerExpired(e.Ctx(cmd))
				r = r.Date(pDate)
				if changed("whois") {
					r = r.Whois(pWhois)
				}
				if changed("offset") {
					r = r.Offset(pOffset)
				}
				if changed("limit") {
					r = r.Limit(pLimit)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Stream(rb, resp, err)
			case Variant{Version: "3.3", Sample: true}:
				r := e.Client().DatabasesStreamingAPI.StreamDomainerExpiredSample(e.Ctx(cmd))
				if changed("whois") {
					r = r.Whois(pWhois)
				}
				if changed("offset") {
					r = r.Offset(pOffset)
				}
				if changed("limit") {
					r = r.Limit(pLimit)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Stream(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.BoolVar(&sample, "sample", false, "Get the sample data instead of the full file")
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd. Streaming always requires a date, unlike the download endpoints. (required without --sample)")
	fs.Int64Var(&pLimit, "limit", 0, "Maximum data rows to return. Omit for the whole file. limit=0 returns the header row on its own.")
	fs.Int64Var(&pOffset, "offset", 0, "Data rows to skip from the start of the file. The header row is never counted. Rows are skipped by reading forward, so a large offset costs more than a small one.")
	fs.BoolVar(&pWhois, "whois", false, "true streams the full WHOIS record per domain with a CSV header row; false streams only the domain names, one per line and with no header. The cleaned file types exist only in the WHOIS form, so pass true for those.")
	return c
}
func cmdDbExpiredCleanedDownload(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date": {Variant{Version: "3.1"}},
	}
	c := &cobra.Command{
		Use:   "download",
		Short: "Download the cleaned expiring domains file",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.1"}, "3.1", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.1"}:
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesExpiringDroppedAPI.DbExpiredCleaned(e.Ctx(cmd))
				if changed("date") {
					r = r.Date(pDate)
				}
				rb, resp, err := r.ExecuteStream()
				fb := "expired-cleaned"
				if changed("date") {
					fb += "-" + pDate
				}
				return e.Download(rb, resp, err, output, fb)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVarP(&output, "output", "o", "", "File to write (- for stdout); default: the file name the server sends")
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd; omit for latest")
	return c
}
func cmdDbExpiredCleanedStream(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
		pLimit     int64
		pOffset    int64
		pWhois     bool
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date":   {Variant{Version: "3.3"}},
		"limit":  {Variant{Version: "3.3"}, Variant{Version: "3.3", Sample: true}},
		"offset": {Variant{Version: "3.3"}, Variant{Version: "3.3", Sample: true}},
		"whois":  {Variant{Version: "3.3"}, Variant{Version: "3.3", Sample: true}},
	}
	c := &cobra.Command{
		Use:   "stream",
		Short: "Stream the cleaned expiring domains file",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.3"}, "3.3", true)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.3"}:
				if !changed("date") {
					return usagef("--date is required")
				}
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesStreamingAPI.StreamDomainerExpiredCleaned(e.Ctx(cmd))
				r = r.Date(pDate)
				if changed("whois") {
					r = r.Whois(pWhois)
				}
				if changed("offset") {
					r = r.Offset(pOffset)
				}
				if changed("limit") {
					r = r.Limit(pLimit)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Stream(rb, resp, err)
			case Variant{Version: "3.3", Sample: true}:
				r := e.Client().DatabasesStreamingAPI.StreamDomainerExpiredCleanedSample(e.Ctx(cmd))
				if changed("whois") {
					r = r.Whois(pWhois)
				}
				if changed("offset") {
					r = r.Offset(pOffset)
				}
				if changed("limit") {
					r = r.Limit(pLimit)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Stream(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.BoolVar(&sample, "sample", false, "Get the sample data instead of the full file")
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd. Streaming always requires a date, unlike the download endpoints. (required without --sample)")
	fs.Int64Var(&pLimit, "limit", 0, "Maximum data rows to return. Omit for the whole file. limit=0 returns the header row on its own.")
	fs.Int64Var(&pOffset, "offset", 0, "Data rows to skip from the start of the file. The header row is never counted. Rows are skipped by reading forward, so a large offset costs more than a small one.")
	fs.BoolVar(&pWhois, "whois", false, "true streams the full WHOIS record per domain with a CSV header row; false streams only the domain names, one per line and with no header. The cleaned file types exist only in the WHOIS form, so pass true for those.")
	return c
}
func cmdDbExpiredCleanedEmailStream(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
		pLimit     int64
		pOffset    int64
		pWhois     bool
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date":   {Variant{Version: "3.3"}},
		"limit":  {Variant{Version: "3.3"}},
		"offset": {Variant{Version: "3.3"}},
		"whois":  {Variant{Version: "3.3"}},
	}
	c := &cobra.Command{
		Use:   "stream",
		Short: "Stream expiring domains with emails",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.3"}, "3.3", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.3"}:
				if !changed("date") {
					return usagef("--date is required")
				}
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesStreamingAPI.StreamDomainerExpiredCleanedEmail(e.Ctx(cmd))
				r = r.Date(pDate)
				if changed("whois") {
					r = r.Whois(pWhois)
				}
				if changed("offset") {
					r = r.Offset(pOffset)
				}
				if changed("limit") {
					r = r.Limit(pLimit)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Stream(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd. Streaming always requires a date, unlike the download endpoints. (required)")
	fs.Int64Var(&pLimit, "limit", 0, "Maximum data rows to return. Omit for the whole file. limit=0 returns the header row on its own.")
	fs.Int64Var(&pOffset, "offset", 0, "Data rows to skip from the start of the file. The header row is never counted. Rows are skipped by reading forward, so a large offset costs more than a small one.")
	fs.BoolVar(&pWhois, "whois", false, "true streams the full WHOIS record per domain with a CSV header row; false streams only the domain names, one per line and with no header. The cleaned file types exist only in the WHOIS form, so pass true for those.")
	return c
}
func cmdDbExpiredCleanedPhoneStream(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
		pLimit     int64
		pOffset    int64
		pWhois     bool
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date":   {Variant{Version: "3.3"}},
		"limit":  {Variant{Version: "3.3"}},
		"offset": {Variant{Version: "3.3"}},
		"whois":  {Variant{Version: "3.3"}},
	}
	c := &cobra.Command{
		Use:   "stream",
		Short: "Stream expiring domains with phones",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.3"}, "3.3", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.3"}:
				if !changed("date") {
					return usagef("--date is required")
				}
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesStreamingAPI.StreamDomainerExpiredCleanedPhone(e.Ctx(cmd))
				r = r.Date(pDate)
				if changed("whois") {
					r = r.Whois(pWhois)
				}
				if changed("offset") {
					r = r.Offset(pOffset)
				}
				if changed("limit") {
					r = r.Limit(pLimit)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Stream(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd. Streaming always requires a date, unlike the download endpoints. (required)")
	fs.Int64Var(&pLimit, "limit", 0, "Maximum data rows to return. Omit for the whole file. limit=0 returns the header row on its own.")
	fs.Int64Var(&pOffset, "offset", 0, "Data rows to skip from the start of the file. The header row is never counted. Rows are skipped by reading forward, so a large offset costs more than a small one.")
	fs.BoolVar(&pWhois, "whois", false, "true streams the full WHOIS record per domain with a CSV header row; false streams only the domain names, one per line and with no header. The cleaned file types exist only in the WHOIS form, so pass true for those.")
	return c
}
func cmdDbIpCityDownload(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date": {Variant{Version: "3.3"}},
	}
	c := &cobra.Command{
		Use:   "download",
		Short: "Download the IP to city snapshot",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.3"}, "3.3", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.3"}:
				if !changed("date") {
					return usagef("--date is required")
				}
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesIPGeolocationAPI.DbIpCity(e.Ctx(cmd))
				r = r.Date(pDate)
				rb, resp, err := r.ExecuteStream()
				fb := "ip-city"
				if changed("date") {
					fb += "-" + pDate
				}
				return e.Download(rb, resp, err, output, fb)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVarP(&output, "output", "o", "", "File to write (- for stdout); default: the file name the server sends")
	fs.StringVar(&pDate, "date", "", "(required)")
	return c
}
func cmdDbIpCityStatus(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{}
	c := &cobra.Command{
		Use:   "status",
		Short: "Available dates of the IP to city snapshot",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.3"}, "3.3", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.3"}:
				r := e.Client().DatabasesIPGeolocationAPI.DbIpCityStatus(e.Ctx(cmd))
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	return c
}
func cmdDbIpCountryDownload(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date": {Variant{Version: "3.3"}},
	}
	c := &cobra.Command{
		Use:   "download",
		Short: "Download the IP to country snapshot",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.3"}, "3.3", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.3"}:
				if !changed("date") {
					return usagef("--date is required")
				}
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesIPGeolocationAPI.DbIpCountry(e.Ctx(cmd))
				r = r.Date(pDate)
				rb, resp, err := r.ExecuteStream()
				fb := "ip-country"
				if changed("date") {
					fb += "-" + pDate
				}
				return e.Download(rb, resp, err, output, fb)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVarP(&output, "output", "o", "", "File to write (- for stdout); default: the file name the server sends")
	fs.StringVar(&pDate, "date", "", "(required)")
	return c
}
func cmdDbIpCountryStatus(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{}
	c := &cobra.Command{
		Use:   "status",
		Short: "Available dates of the IP to country snapshot",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.3"}, "3.3", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.3"}:
				r := e.Client().DatabasesIPGeolocationAPI.DbIpCountryStatus(e.Ctx(cmd))
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	return c
}
func cmdDbIpSecurityDownload(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date": {Variant{Version: "3.3"}},
	}
	c := &cobra.Command{
		Use:   "download",
		Short: "Download the IP security snapshot",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.3"}, "3.3", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.3"}:
				if !changed("date") {
					return usagef("--date is required")
				}
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesIPSecurityAPI.DbIpSecurity(e.Ctx(cmd))
				r = r.Date(pDate)
				rb, resp, err := r.ExecuteStream()
				fb := "ip-security"
				if changed("date") {
					fb += "-" + pDate
				}
				return e.Download(rb, resp, err, output, fb)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVarP(&output, "output", "o", "", "File to write (- for stdout); default: the file name the server sends")
	fs.StringVar(&pDate, "date", "", "(required)")
	return c
}
func cmdDbIpSecurityStatus(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{}
	c := &cobra.Command{
		Use:   "status",
		Short: "Available dates of the IP security snapshot",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.3"}, "3.3", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.3"}:
				r := e.Client().DatabasesIPSecurityAPI.DbIpSecurityStatus(e.Ctx(cmd))
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	return c
}
func cmdDbIpWhoisDownload(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date": {Variant{Version: "3.3"}},
	}
	c := &cobra.Command{
		Use:   "download",
		Short: "Download the IP WHOIS snapshot",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.3"}, "3.3", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.3"}:
				if !changed("date") {
					return usagef("--date is required")
				}
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesIPWHOISAPI.DbIpWhois(e.Ctx(cmd))
				r = r.Date(pDate)
				rb, resp, err := r.ExecuteStream()
				fb := "ip-whois"
				if changed("date") {
					fb += "-" + pDate
				}
				return e.Download(rb, resp, err, output, fb)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVarP(&output, "output", "o", "", "File to write (- for stdout); default: the file name the server sends")
	fs.StringVar(&pDate, "date", "", "(required)")
	return c
}
func cmdDbIpWhoisStatus(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{}
	c := &cobra.Command{
		Use:   "status",
		Short: "Available dates of the IP WHOIS snapshot",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.3"}, "3.3", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.3"}:
				r := e.Client().DatabasesIPWHOISAPI.DbIpWhoisStatus(e.Ctx(cmd))
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	return c
}
func cmdDbNewlyCctldDownload(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
		pTlds      string
		pWhois     bool
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date":  {Variant{Version: "3.1"}},
		"tlds":  {Variant{Version: "3.1"}},
		"whois": {Variant{Version: "3.1"}},
	}
	c := &cobra.Command{
		Use:   "download",
		Short: "Download the newly registered ccTLD file",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.1"}, "3.1", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.1"}:
				if !changed("whois") {
					return usagef("--whois is required")
				}
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesNewlyRegisteredAPI.DbNewlyCctld(e.Ctx(cmd))
				r = r.Whois(pWhois)
				if changed("date") {
					r = r.Date(pDate)
				}
				if changed("tlds") {
					r = r.Tlds(pTlds)
				}
				rb, resp, err := r.ExecuteStream()
				fb := "newly-cctld"
				if changed("date") {
					fb += "-" + pDate
				}
				return e.Download(rb, resp, err, output, fb)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVarP(&output, "output", "o", "", "File to write (- for stdout); default: the file name the server sends")
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd; omit for latest")
	fs.StringVar(&pTlds, "tlds", "", "")
	fs.BoolVar(&pWhois, "whois", false, "(required)")
	return c
}
func cmdDbNewlyCctldJson(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
		pTlds      string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date": {Variant{Version: "3.1"}},
		"tlds": {Variant{Version: "3.1"}},
	}
	c := &cobra.Command{
		Use:   "json",
		Short: "Newly registered ccTLD domains as JSON",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.1"}, "3.1", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.1"}:
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesNewlyRegisteredAPI.DbNewlyCctldJson(e.Ctx(cmd))
				if changed("date") {
					r = r.Date(pDate)
				}
				if changed("tlds") {
					r = r.Tlds(pTlds)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd; omit for latest")
	fs.StringVar(&pTlds, "tlds", "", "")
	return c
}
func cmdDbNewlyCctldStream(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
		pLimit     int64
		pOffset    int64
		pWhois     bool
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date":   {Variant{Version: "3.3"}},
		"limit":  {Variant{Version: "3.3"}, Variant{Version: "3.3", Sample: true}},
		"offset": {Variant{Version: "3.3"}, Variant{Version: "3.3", Sample: true}},
		"whois":  {Variant{Version: "3.3"}, Variant{Version: "3.3", Sample: true}},
	}
	c := &cobra.Command{
		Use:   "stream",
		Short: "Stream the newly registered ccTLD file",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.3"}, "3.3", true)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.3"}:
				if !changed("date") {
					return usagef("--date is required")
				}
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesStreamingAPI.StreamDomainerCctld(e.Ctx(cmd))
				r = r.Date(pDate)
				if changed("whois") {
					r = r.Whois(pWhois)
				}
				if changed("offset") {
					r = r.Offset(pOffset)
				}
				if changed("limit") {
					r = r.Limit(pLimit)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Stream(rb, resp, err)
			case Variant{Version: "3.3", Sample: true}:
				r := e.Client().DatabasesStreamingAPI.StreamDomainerCctldSample(e.Ctx(cmd))
				if changed("whois") {
					r = r.Whois(pWhois)
				}
				if changed("offset") {
					r = r.Offset(pOffset)
				}
				if changed("limit") {
					r = r.Limit(pLimit)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Stream(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.BoolVar(&sample, "sample", false, "Get the sample data instead of the full file")
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd. Streaming always requires a date, unlike the download endpoints. (required without --sample)")
	fs.Int64Var(&pLimit, "limit", 0, "Maximum data rows to return. Omit for the whole file. limit=0 returns the header row on its own.")
	fs.Int64Var(&pOffset, "offset", 0, "Data rows to skip from the start of the file. The header row is never counted. Rows are skipped by reading forward, so a large offset costs more than a small one.")
	fs.BoolVar(&pWhois, "whois", false, "true streams the full WHOIS record per domain with a CSV header row; false streams only the domain names, one per line and with no header. The cleaned file types exist only in the WHOIS form, so pass true for those.")
	return c
}
func cmdDbNewlyCctldCleanedDownload(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date": {Variant{Version: "3.1"}},
	}
	c := &cobra.Command{
		Use:   "download",
		Short: "Download the cleaned newly registered ccTLD file",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.1"}, "3.1", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.1"}:
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesNewlyRegisteredAPI.DbNewlyCctldCleaned(e.Ctx(cmd))
				if changed("date") {
					r = r.Date(pDate)
				}
				rb, resp, err := r.ExecuteStream()
				fb := "newly-cctld-cleaned"
				if changed("date") {
					fb += "-" + pDate
				}
				return e.Download(rb, resp, err, output, fb)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVarP(&output, "output", "o", "", "File to write (- for stdout); default: the file name the server sends")
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd; omit for latest")
	return c
}
func cmdDbNewlyCctldCleanedStream(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
		pLimit     int64
		pOffset    int64
		pWhois     bool
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date":   {Variant{Version: "3.3"}},
		"limit":  {Variant{Version: "3.3"}, Variant{Version: "3.3", Sample: true}},
		"offset": {Variant{Version: "3.3"}, Variant{Version: "3.3", Sample: true}},
		"whois":  {Variant{Version: "3.3"}, Variant{Version: "3.3", Sample: true}},
	}
	c := &cobra.Command{
		Use:   "stream",
		Short: "Stream the cleaned newly registered ccTLD file",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.3"}, "3.3", true)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.3"}:
				if !changed("date") {
					return usagef("--date is required")
				}
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesStreamingAPI.StreamDomainerCctldCleaned(e.Ctx(cmd))
				r = r.Date(pDate)
				if changed("whois") {
					r = r.Whois(pWhois)
				}
				if changed("offset") {
					r = r.Offset(pOffset)
				}
				if changed("limit") {
					r = r.Limit(pLimit)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Stream(rb, resp, err)
			case Variant{Version: "3.3", Sample: true}:
				r := e.Client().DatabasesStreamingAPI.StreamDomainerCctldCleanedSample(e.Ctx(cmd))
				if changed("whois") {
					r = r.Whois(pWhois)
				}
				if changed("offset") {
					r = r.Offset(pOffset)
				}
				if changed("limit") {
					r = r.Limit(pLimit)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Stream(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.BoolVar(&sample, "sample", false, "Get the sample data instead of the full file")
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd. Streaming always requires a date, unlike the download endpoints. (required without --sample)")
	fs.Int64Var(&pLimit, "limit", 0, "Maximum data rows to return. Omit for the whole file. limit=0 returns the header row on its own.")
	fs.Int64Var(&pOffset, "offset", 0, "Data rows to skip from the start of the file. The header row is never counted. Rows are skipped by reading forward, so a large offset costs more than a small one.")
	fs.BoolVar(&pWhois, "whois", false, "true streams the full WHOIS record per domain with a CSV header row; false streams only the domain names, one per line and with no header. The cleaned file types exist only in the WHOIS form, so pass true for those.")
	return c
}
func cmdDbNewlyCctldCleanedEmailStream(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
		pLimit     int64
		pOffset    int64
		pWhois     bool
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date":   {Variant{Version: "3.3"}},
		"limit":  {Variant{Version: "3.3"}},
		"offset": {Variant{Version: "3.3"}},
		"whois":  {Variant{Version: "3.3"}},
	}
	c := &cobra.Command{
		Use:   "stream",
		Short: "Stream newly registered ccTLD domains with emails",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.3"}, "3.3", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.3"}:
				if !changed("date") {
					return usagef("--date is required")
				}
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesStreamingAPI.StreamDomainerCctldCleanedEmail(e.Ctx(cmd))
				r = r.Date(pDate)
				if changed("whois") {
					r = r.Whois(pWhois)
				}
				if changed("offset") {
					r = r.Offset(pOffset)
				}
				if changed("limit") {
					r = r.Limit(pLimit)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Stream(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd. Streaming always requires a date, unlike the download endpoints. (required)")
	fs.Int64Var(&pLimit, "limit", 0, "Maximum data rows to return. Omit for the whole file. limit=0 returns the header row on its own.")
	fs.Int64Var(&pOffset, "offset", 0, "Data rows to skip from the start of the file. The header row is never counted. Rows are skipped by reading forward, so a large offset costs more than a small one.")
	fs.BoolVar(&pWhois, "whois", false, "true streams the full WHOIS record per domain with a CSV header row; false streams only the domain names, one per line and with no header. The cleaned file types exist only in the WHOIS form, so pass true for those.")
	return c
}
func cmdDbNewlyCctldCleanedPhoneStream(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
		pLimit     int64
		pOffset    int64
		pWhois     bool
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date":   {Variant{Version: "3.3"}},
		"limit":  {Variant{Version: "3.3"}},
		"offset": {Variant{Version: "3.3"}},
		"whois":  {Variant{Version: "3.3"}},
	}
	c := &cobra.Command{
		Use:   "stream",
		Short: "Stream newly registered ccTLD domains with phones",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.3"}, "3.3", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.3"}:
				if !changed("date") {
					return usagef("--date is required")
				}
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesStreamingAPI.StreamDomainerCctldCleanedPhone(e.Ctx(cmd))
				r = r.Date(pDate)
				if changed("whois") {
					r = r.Whois(pWhois)
				}
				if changed("offset") {
					r = r.Offset(pOffset)
				}
				if changed("limit") {
					r = r.Limit(pLimit)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Stream(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd. Streaming always requires a date, unlike the download endpoints. (required)")
	fs.Int64Var(&pLimit, "limit", 0, "Maximum data rows to return. Omit for the whole file. limit=0 returns the header row on its own.")
	fs.Int64Var(&pOffset, "offset", 0, "Data rows to skip from the start of the file. The header row is never counted. Rows are skipped by reading forward, so a large offset costs more than a small one.")
	fs.BoolVar(&pWhois, "whois", false, "true streams the full WHOIS record per domain with a CSV header row; false streams only the domain names, one per line and with no header. The cleaned file types exist only in the WHOIS form, so pass true for those.")
	return c
}
func cmdDbNewlyDnsDownload(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date": {Variant{Version: "3.1"}},
	}
	c := &cobra.Command{
		Use:   "download",
		Short: "Download DNS records of newly registered domains",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.1"}, "3.1", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.1"}:
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesNewlyRegisteredAPI.DbNewlyDns(e.Ctx(cmd))
				if changed("date") {
					r = r.Date(pDate)
				}
				rb, resp, err := r.ExecuteStream()
				fb := "newly-dns"
				if changed("date") {
					fb += "-" + pDate
				}
				return e.Download(rb, resp, err, output, fb)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVarP(&output, "output", "o", "", "File to write (- for stdout); default: the file name the server sends")
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd; omit for latest")
	return c
}
func cmdDbNewlyGtldDownload(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
		pTlds      string
		pWhois     bool
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date":  {Variant{Version: "3.1"}},
		"tlds":  {Variant{Version: "3.1"}},
		"whois": {Variant{Version: "3.1"}},
	}
	c := &cobra.Command{
		Use:   "download",
		Short: "Download the newly registered gTLD file",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.1"}, "3.1", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.1"}:
				if !changed("whois") {
					return usagef("--whois is required")
				}
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesNewlyRegisteredAPI.DbNewlyGtld(e.Ctx(cmd))
				r = r.Whois(pWhois)
				if changed("date") {
					r = r.Date(pDate)
				}
				if changed("tlds") {
					r = r.Tlds(pTlds)
				}
				rb, resp, err := r.ExecuteStream()
				fb := "newly-gtld"
				if changed("date") {
					fb += "-" + pDate
				}
				return e.Download(rb, resp, err, output, fb)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVarP(&output, "output", "o", "", "File to write (- for stdout); default: the file name the server sends")
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd; omit for latest")
	fs.StringVar(&pTlds, "tlds", "", "")
	fs.BoolVar(&pWhois, "whois", false, "(required)")
	return c
}
func cmdDbNewlyGtldJson(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
		pTlds      string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date": {Variant{Version: "3.1"}},
		"tlds": {Variant{Version: "3.1"}},
	}
	c := &cobra.Command{
		Use:   "json",
		Short: "Newly registered gTLD domains as JSON",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.1"}, "3.1", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.1"}:
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesNewlyRegisteredAPI.DbNewlyGtldJson(e.Ctx(cmd))
				if changed("date") {
					r = r.Date(pDate)
				}
				if changed("tlds") {
					r = r.Tlds(pTlds)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd; omit for latest")
	fs.StringVar(&pTlds, "tlds", "", "")
	return c
}
func cmdDbNewlyGtldStream(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
		pLimit     int64
		pOffset    int64
		pWhois     bool
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date":   {Variant{Version: "3.3"}},
		"limit":  {Variant{Version: "3.3"}, Variant{Version: "3.3", Sample: true}},
		"offset": {Variant{Version: "3.3"}, Variant{Version: "3.3", Sample: true}},
		"whois":  {Variant{Version: "3.3"}, Variant{Version: "3.3", Sample: true}},
	}
	c := &cobra.Command{
		Use:   "stream",
		Short: "Stream the newly registered gTLD file",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.3"}, "3.3", true)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.3"}:
				if !changed("date") {
					return usagef("--date is required")
				}
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesStreamingAPI.StreamDomainerGtld(e.Ctx(cmd))
				r = r.Date(pDate)
				if changed("whois") {
					r = r.Whois(pWhois)
				}
				if changed("offset") {
					r = r.Offset(pOffset)
				}
				if changed("limit") {
					r = r.Limit(pLimit)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Stream(rb, resp, err)
			case Variant{Version: "3.3", Sample: true}:
				r := e.Client().DatabasesStreamingAPI.StreamDomainerGtldSample(e.Ctx(cmd))
				if changed("whois") {
					r = r.Whois(pWhois)
				}
				if changed("offset") {
					r = r.Offset(pOffset)
				}
				if changed("limit") {
					r = r.Limit(pLimit)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Stream(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.BoolVar(&sample, "sample", false, "Get the sample data instead of the full file")
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd. Streaming always requires a date, unlike the download endpoints. (required without --sample)")
	fs.Int64Var(&pLimit, "limit", 0, "Maximum data rows to return. Omit for the whole file. limit=0 returns the header row on its own.")
	fs.Int64Var(&pOffset, "offset", 0, "Data rows to skip from the start of the file. The header row is never counted. Rows are skipped by reading forward, so a large offset costs more than a small one.")
	fs.BoolVar(&pWhois, "whois", false, "true streams the full WHOIS record per domain with a CSV header row; false streams only the domain names, one per line and with no header. The cleaned file types exist only in the WHOIS form, so pass true for those.")
	return c
}
func cmdDbNewlyGtldCleanedDownload(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date": {Variant{Version: "3.1"}},
	}
	c := &cobra.Command{
		Use:   "download",
		Short: "Download the cleaned newly registered gTLD file",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.1"}, "3.1", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.1"}:
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesNewlyRegisteredAPI.DbNewlyGtldCleaned(e.Ctx(cmd))
				if changed("date") {
					r = r.Date(pDate)
				}
				rb, resp, err := r.ExecuteStream()
				fb := "newly-gtld-cleaned"
				if changed("date") {
					fb += "-" + pDate
				}
				return e.Download(rb, resp, err, output, fb)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVarP(&output, "output", "o", "", "File to write (- for stdout); default: the file name the server sends")
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd; omit for latest")
	return c
}
func cmdDbNewlyGtldCleanedStream(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
		pLimit     int64
		pOffset    int64
		pWhois     bool
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date":   {Variant{Version: "3.3"}},
		"limit":  {Variant{Version: "3.3"}, Variant{Version: "3.3", Sample: true}},
		"offset": {Variant{Version: "3.3"}, Variant{Version: "3.3", Sample: true}},
		"whois":  {Variant{Version: "3.3"}, Variant{Version: "3.3", Sample: true}},
	}
	c := &cobra.Command{
		Use:   "stream",
		Short: "Stream the cleaned newly registered gTLD file",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.3"}, "3.3", true)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.3"}:
				if !changed("date") {
					return usagef("--date is required")
				}
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesStreamingAPI.StreamDomainerGtldCleaned(e.Ctx(cmd))
				r = r.Date(pDate)
				if changed("whois") {
					r = r.Whois(pWhois)
				}
				if changed("offset") {
					r = r.Offset(pOffset)
				}
				if changed("limit") {
					r = r.Limit(pLimit)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Stream(rb, resp, err)
			case Variant{Version: "3.3", Sample: true}:
				r := e.Client().DatabasesStreamingAPI.StreamDomainerGtldCleanedSample(e.Ctx(cmd))
				if changed("whois") {
					r = r.Whois(pWhois)
				}
				if changed("offset") {
					r = r.Offset(pOffset)
				}
				if changed("limit") {
					r = r.Limit(pLimit)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Stream(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.BoolVar(&sample, "sample", false, "Get the sample data instead of the full file")
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd. Streaming always requires a date, unlike the download endpoints. (required without --sample)")
	fs.Int64Var(&pLimit, "limit", 0, "Maximum data rows to return. Omit for the whole file. limit=0 returns the header row on its own.")
	fs.Int64Var(&pOffset, "offset", 0, "Data rows to skip from the start of the file. The header row is never counted. Rows are skipped by reading forward, so a large offset costs more than a small one.")
	fs.BoolVar(&pWhois, "whois", false, "true streams the full WHOIS record per domain with a CSV header row; false streams only the domain names, one per line and with no header. The cleaned file types exist only in the WHOIS form, so pass true for those.")
	return c
}
func cmdDbNewlyGtldCleanedEmailStream(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
		pLimit     int64
		pOffset    int64
		pWhois     bool
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date":   {Variant{Version: "3.3"}},
		"limit":  {Variant{Version: "3.3"}},
		"offset": {Variant{Version: "3.3"}},
		"whois":  {Variant{Version: "3.3"}},
	}
	c := &cobra.Command{
		Use:   "stream",
		Short: "Stream newly registered gTLD domains with emails",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.3"}, "3.3", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.3"}:
				if !changed("date") {
					return usagef("--date is required")
				}
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesStreamingAPI.StreamDomainerGtldCleanedEmail(e.Ctx(cmd))
				r = r.Date(pDate)
				if changed("whois") {
					r = r.Whois(pWhois)
				}
				if changed("offset") {
					r = r.Offset(pOffset)
				}
				if changed("limit") {
					r = r.Limit(pLimit)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Stream(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd. Streaming always requires a date, unlike the download endpoints. (required)")
	fs.Int64Var(&pLimit, "limit", 0, "Maximum data rows to return. Omit for the whole file. limit=0 returns the header row on its own.")
	fs.Int64Var(&pOffset, "offset", 0, "Data rows to skip from the start of the file. The header row is never counted. Rows are skipped by reading forward, so a large offset costs more than a small one.")
	fs.BoolVar(&pWhois, "whois", false, "true streams the full WHOIS record per domain with a CSV header row; false streams only the domain names, one per line and with no header. The cleaned file types exist only in the WHOIS form, so pass true for those.")
	return c
}
func cmdDbNewlyGtldCleanedPhoneStream(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
		pLimit     int64
		pOffset    int64
		pWhois     bool
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date":   {Variant{Version: "3.3"}},
		"limit":  {Variant{Version: "3.3"}},
		"offset": {Variant{Version: "3.3"}},
		"whois":  {Variant{Version: "3.3"}},
	}
	c := &cobra.Command{
		Use:   "stream",
		Short: "Stream newly registered gTLD domains with phones",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.3"}, "3.3", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.3"}:
				if !changed("date") {
					return usagef("--date is required")
				}
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesStreamingAPI.StreamDomainerGtldCleanedPhone(e.Ctx(cmd))
				r = r.Date(pDate)
				if changed("whois") {
					r = r.Whois(pWhois)
				}
				if changed("offset") {
					r = r.Offset(pOffset)
				}
				if changed("limit") {
					r = r.Limit(pLimit)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Stream(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd. Streaming always requires a date, unlike the download endpoints. (required)")
	fs.Int64Var(&pLimit, "limit", 0, "Maximum data rows to return. Omit for the whole file. limit=0 returns the header row on its own.")
	fs.Int64Var(&pOffset, "offset", 0, "Data rows to skip from the start of the file. The header row is never counted. Rows are skipped by reading forward, so a large offset costs more than a small one.")
	fs.BoolVar(&pWhois, "whois", false, "true streams the full WHOIS record per domain with a CSV header row; false streams only the domain names, one per line and with no header. The cleaned file types exist only in the WHOIS form, so pass true for those.")
	return c
}
func cmdDbStatus(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{}
	c := &cobra.Command{
		Use:   "status",
		Short: "Latest available date of every database file",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.4"}, "3.4", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.4"}:
				r := e.Client().AccountAPI.DatabaseFileStatus(e.Ctx(cmd))
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	return c
}
func cmdDbSubdomainsDailyDownload(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date": {Variant{Version: "3.2"}},
	}
	c := &cobra.Command{
		Use:   "download",
		Short: "Download the daily subdomain update",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.2"}, "3.2", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.2"}:
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesSubdomainsAPI.DbSubdomainsDaily(e.Ctx(cmd))
				if changed("date") {
					r = r.Date(pDate)
				}
				rb, resp, err := r.ExecuteStream()
				fb := "subdomains-daily"
				if changed("date") {
					fb += "-" + pDate
				}
				return e.Download(rb, resp, err, output, fb)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVarP(&output, "output", "o", "", "File to write (- for stdout); default: the file name the server sends")
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd; omit for latest")
	return c
}
func cmdDbSubdomainsMonthlyDownload(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date": {Variant{Version: "3.2"}},
	}
	c := &cobra.Command{
		Use:   "download",
		Short: "Download the monthly subdomain update",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.2"}, "3.2", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.2"}:
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesSubdomainsAPI.DbSubdomainsMonthly(e.Ctx(cmd))
				if changed("date") {
					r = r.Date(pDate)
				}
				rb, resp, err := r.ExecuteStream()
				fb := "subdomains-monthly"
				if changed("date") {
					fb += "-" + pDate
				}
				return e.Download(rb, resp, err, output, fb)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVarP(&output, "output", "o", "", "File to write (- for stdout); default: the file name the server sends")
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd; omit for latest")
	return c
}
func cmdDbSubdomainsWeeklyDownload(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date": {Variant{Version: "3.2"}},
	}
	c := &cobra.Command{
		Use:   "download",
		Short: "Download the weekly subdomain update",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.2"}, "3.2", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.2"}:
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesSubdomainsAPI.DbSubdomainsWeekly(e.Ctx(cmd))
				if changed("date") {
					r = r.Date(pDate)
				}
				rb, resp, err := r.ExecuteStream()
				fb := "subdomains-weekly"
				if changed("date") {
					fb += "-" + pDate
				}
				return e.Download(rb, resp, err, output, fb)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVarP(&output, "output", "o", "", "File to write (- for stdout); default: the file name the server sends")
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd; omit for latest")
	return c
}
func cmdDbThreatFeedMalwareDownload(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date": {Variant{Version: "3.4"}},
	}
	c := &cobra.Command{
		Use:   "download",
		Short: "Download the malware feed",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.4"}, "3.4", true)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.4"}:
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesThreatFeedAPI.DownloadThreatFeedMalware(e.Ctx(cmd))
				if changed("date") {
					r = r.Date(pDate)
				}
				rb, resp, err := r.ExecuteStream()
				fb := "threat-feed-malware"
				if changed("date") {
					fb += "-" + pDate
				}
				return e.Download(rb, resp, err, output, fb)
			case Variant{Version: "3.4", Sample: true}:
				r := e.Client().DatabasesThreatFeedAPI.DownloadThreatFeedMalwareSample(e.Ctx(cmd))
				rb, resp, err := r.ExecuteStream()
				fb := "threat-feed-malware-sample"
				return e.Download(rb, resp, err, output, fb)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.BoolVar(&sample, "sample", false, "Get the sample data instead of the full file")
	fs.StringVarP(&output, "output", "o", "", "File to write (- for stdout); default: the file name the server sends")
	fs.StringVar(&pDate, "date", "", "Feed date (yyyy-MM-dd); omit for the full dump of the feed (not with --sample)")
	return c
}
func cmdDbThreatFeedMalwareStream(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
		pLimit     int64
		pOffset    int64
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date":   {Variant{Version: "3.4"}},
		"limit":  {Variant{Version: "3.4"}, Variant{Version: "3.4", Sample: true}},
		"offset": {Variant{Version: "3.4"}, Variant{Version: "3.4", Sample: true}},
	}
	c := &cobra.Command{
		Use:   "stream",
		Short: "Stream the malware feed",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.4"}, "3.4", true)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.4"}:
				if !changed("date") {
					return usagef("--date is required")
				}
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesStreamingAPI.StreamThreatFeedMalware(e.Ctx(cmd))
				r = r.Date(pDate)
				if changed("offset") {
					r = r.Offset(pOffset)
				}
				if changed("limit") {
					r = r.Limit(pLimit)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Stream(rb, resp, err)
			case Variant{Version: "3.4", Sample: true}:
				r := e.Client().DatabasesStreamingAPI.StreamThreatFeedMalwareSample(e.Ctx(cmd))
				if changed("offset") {
					r = r.Offset(pOffset)
				}
				if changed("limit") {
					r = r.Limit(pLimit)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Stream(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.BoolVar(&sample, "sample", false, "Get the sample data instead of the full file")
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd. Streaming always requires a date, unlike the download endpoints. (required without --sample)")
	fs.Int64Var(&pLimit, "limit", 0, "Maximum data rows to return. Omit for the whole file. limit=0 returns the header row on its own.")
	fs.Int64Var(&pOffset, "offset", 0, "Data rows to skip from the start of the file. The header row is never counted. Rows are skipped by reading forward, so a large offset costs more than a small one.")
	return c
}
func cmdDbThreatFeedPhishingDownload(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date": {Variant{Version: "3.4"}},
	}
	c := &cobra.Command{
		Use:   "download",
		Short: "Download the phishing feed",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.4"}, "3.4", true)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.4"}:
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesThreatFeedAPI.DownloadThreatFeedPhishing(e.Ctx(cmd))
				if changed("date") {
					r = r.Date(pDate)
				}
				rb, resp, err := r.ExecuteStream()
				fb := "threat-feed-phishing"
				if changed("date") {
					fb += "-" + pDate
				}
				return e.Download(rb, resp, err, output, fb)
			case Variant{Version: "3.4", Sample: true}:
				r := e.Client().DatabasesThreatFeedAPI.DownloadThreatFeedPhishingSample(e.Ctx(cmd))
				rb, resp, err := r.ExecuteStream()
				fb := "threat-feed-phishing-sample"
				return e.Download(rb, resp, err, output, fb)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.BoolVar(&sample, "sample", false, "Get the sample data instead of the full file")
	fs.StringVarP(&output, "output", "o", "", "File to write (- for stdout); default: the file name the server sends")
	fs.StringVar(&pDate, "date", "", "Feed date (yyyy-MM-dd); omit for the full dump of the feed (not with --sample)")
	return c
}
func cmdDbThreatFeedPhishingStream(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
		pLimit     int64
		pOffset    int64
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date":   {Variant{Version: "3.4"}},
		"limit":  {Variant{Version: "3.4"}, Variant{Version: "3.4", Sample: true}},
		"offset": {Variant{Version: "3.4"}, Variant{Version: "3.4", Sample: true}},
	}
	c := &cobra.Command{
		Use:   "stream",
		Short: "Stream the phishing feed",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.4"}, "3.4", true)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.4"}:
				if !changed("date") {
					return usagef("--date is required")
				}
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesStreamingAPI.StreamThreatFeedPhishing(e.Ctx(cmd))
				r = r.Date(pDate)
				if changed("offset") {
					r = r.Offset(pOffset)
				}
				if changed("limit") {
					r = r.Limit(pLimit)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Stream(rb, resp, err)
			case Variant{Version: "3.4", Sample: true}:
				r := e.Client().DatabasesStreamingAPI.StreamThreatFeedPhishingSample(e.Ctx(cmd))
				if changed("offset") {
					r = r.Offset(pOffset)
				}
				if changed("limit") {
					r = r.Limit(pLimit)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Stream(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.BoolVar(&sample, "sample", false, "Get the sample data instead of the full file")
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd. Streaming always requires a date, unlike the download endpoints. (required without --sample)")
	fs.Int64Var(&pLimit, "limit", 0, "Maximum data rows to return. Omit for the whole file. limit=0 returns the header row on its own.")
	fs.Int64Var(&pOffset, "offset", 0, "Data rows to skip from the start of the file. The header row is never counted. Rows are skipped by reading forward, so a large offset costs more than a small one.")
	return c
}
func cmdDbThreatFeedSpamDownload(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date": {Variant{Version: "3.4"}},
	}
	c := &cobra.Command{
		Use:   "download",
		Short: "Download the spam feed",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.4"}, "3.4", true)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.4"}:
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesThreatFeedAPI.DownloadThreatFeedSpam(e.Ctx(cmd))
				if changed("date") {
					r = r.Date(pDate)
				}
				rb, resp, err := r.ExecuteStream()
				fb := "threat-feed-spam"
				if changed("date") {
					fb += "-" + pDate
				}
				return e.Download(rb, resp, err, output, fb)
			case Variant{Version: "3.4", Sample: true}:
				r := e.Client().DatabasesThreatFeedAPI.DownloadThreatFeedSpamSample(e.Ctx(cmd))
				rb, resp, err := r.ExecuteStream()
				fb := "threat-feed-spam-sample"
				return e.Download(rb, resp, err, output, fb)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.BoolVar(&sample, "sample", false, "Get the sample data instead of the full file")
	fs.StringVarP(&output, "output", "o", "", "File to write (- for stdout); default: the file name the server sends")
	fs.StringVar(&pDate, "date", "", "Feed date (yyyy-MM-dd); omit for the full dump of the feed (not with --sample)")
	return c
}
func cmdDbThreatFeedSpamStream(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
		pLimit     int64
		pOffset    int64
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date":   {Variant{Version: "3.4"}},
		"limit":  {Variant{Version: "3.4"}, Variant{Version: "3.4", Sample: true}},
		"offset": {Variant{Version: "3.4"}, Variant{Version: "3.4", Sample: true}},
	}
	c := &cobra.Command{
		Use:   "stream",
		Short: "Stream the spam feed",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.4"}, "3.4", true)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.4"}:
				if !changed("date") {
					return usagef("--date is required")
				}
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesStreamingAPI.StreamThreatFeedSpam(e.Ctx(cmd))
				r = r.Date(pDate)
				if changed("offset") {
					r = r.Offset(pOffset)
				}
				if changed("limit") {
					r = r.Limit(pLimit)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Stream(rb, resp, err)
			case Variant{Version: "3.4", Sample: true}:
				r := e.Client().DatabasesStreamingAPI.StreamThreatFeedSpamSample(e.Ctx(cmd))
				if changed("offset") {
					r = r.Offset(pOffset)
				}
				if changed("limit") {
					r = r.Limit(pLimit)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Stream(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.BoolVar(&sample, "sample", false, "Get the sample data instead of the full file")
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd. Streaming always requires a date, unlike the download endpoints. (required without --sample)")
	fs.Int64Var(&pLimit, "limit", 0, "Maximum data rows to return. Omit for the whole file. limit=0 returns the header row on its own.")
	fs.Int64Var(&pOffset, "offset", 0, "Data rows to skip from the start of the file. The header row is never counted. Rows are skipped by reading forward, so a large offset costs more than a small one.")
	return c
}
func cmdDbWhoisDailyDownload(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date": {Variant{Version: "3.3"}},
	}
	c := &cobra.Command{
		Use:   "download",
		Short: "Download the daily WHOIS update",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.3"}, "3.3", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.3"}:
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesWHOISAPI.DbWhoisDaily(e.Ctx(cmd))
				if changed("date") {
					r = r.Date(pDate)
				}
				rb, resp, err := r.ExecuteStream()
				fb := "whois-daily"
				if changed("date") {
					fb += "-" + pDate
				}
				return e.Download(rb, resp, err, output, fb)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVarP(&output, "output", "o", "", "File to write (- for stdout); default: the file name the server sends")
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd; omit for latest")
	return c
}
func cmdDbWhoisMonthlyDownload(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date": {Variant{Version: "3.3"}},
	}
	c := &cobra.Command{
		Use:   "download",
		Short: "Download the monthly WHOIS update",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.3"}, "3.3", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.3"}:
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesWHOISAPI.DbWhoisMonthly(e.Ctx(cmd))
				if changed("date") {
					r = r.Date(pDate)
				}
				rb, resp, err := r.ExecuteStream()
				fb := "whois-monthly"
				if changed("date") {
					fb += "-" + pDate
				}
				return e.Download(rb, resp, err, output, fb)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVarP(&output, "output", "o", "", "File to write (- for stdout); default: the file name the server sends")
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd; omit for latest")
	return c
}
func cmdDbWhoisWeeklyDownload(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pDate      string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"date": {Variant{Version: "3.3"}},
	}
	c := &cobra.Command{
		Use:   "download",
		Short: "Download the weekly WHOIS update",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"3.3"}, "3.3", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.3"}:
				if changed("date") {
					if err := checkDate("date", pDate); err != nil {
						return err
					}
				}
				r := e.Client().DatabasesWHOISAPI.DbWhoisWeekly(e.Ctx(cmd))
				if changed("date") {
					r = r.Date(pDate)
				}
				rb, resp, err := r.ExecuteStream()
				fb := "whois-weekly"
				if changed("date") {
					fb += "-" + pDate
				}
				return e.Download(rb, resp, err, output, fb)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVarP(&output, "output", "o", "", "File to write (- for stdout); default: the file name the server sends")
	fs.StringVar(&pDate, "date", "", "yyyy-MM-dd; omit for latest")
	return c
}
func cmdDnsBulk(e *Env) *cobra.Command {
	var (
		apiVersion   string
		sample       bool
		output       string
		file         string
		yes          bool
		pDomainNames []string
		pFormat      string
		pIpAddresses []string
		pType        string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"domain-names": {Variant{Version: "2.0"}},
		"format":       {Variant{Version: "2.0"}},
		"ip-addresses": {Variant{Version: "2.0"}},
		"type":         {Variant{Version: "2.0"}},
	}
	c := &cobra.Command{
		Use:   "bulk [value|-]",
		Short: "Live DNS records for many domains or IPs",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"2.0"}, "2.0", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "2.0"}:
				r := e.Client().DNSAPI.DnsBulk(e.Ctx(cmd))
				if changed("type") {
					r = r.Type_(pType)
				} else {
					r = r.Type_("all")
				}
				if changed("format") {
					r = r.Format(pFormat)
				}
				var body whoisfreaks.DnsBulkRequest
				items, err := readList(cmd, pDomainNames, file, args, e.Stdin)
				if err != nil {
					return err
				}
				if len(items) > 0 {
					body.DomainNames = items
				}
				if changed("ip-addresses") {
					body.IpAddresses = pIpAddresses
				}
				r = r.DnsBulkRequest(body)
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVar(&file, "file", "", "Read the values from this file, one per line")
	fs.StringSliceVar(&pDomainNames, "domain-names", nil, "(alias --domains)")
	fs.StringVar(&pFormat, "format", "json", "[json|xml]")
	fs.StringSliceVar(&pIpAddresses, "ip-addresses", nil, "(alias --ips)")
	fs.StringVar(&pType, "type", "all", "")
	fs.SetNormalizeFunc(func(_ *pflag.FlagSet, name string) pflag.NormalizedName {
		switch name {
		case "domains":
			return "domain-names"
		case "ips":
			return "ip-addresses"
		}
		return pflag.NormalizedName(name)
	})
	return c
}
func cmdDnsHistory(e *Env) *cobra.Command {
	var (
		apiVersion  string
		sample      bool
		output      string
		file        string
		yes         bool
		pDomainName string
		pFormat     string
		pPage       int32
		pSort       string
		pSortBy     string
		pType       string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"domain-name": {Variant{Version: "2.0"}, Variant{Version: "2.2"}, Variant{Version: "2.3"}},
		"format":      {Variant{Version: "2.0"}, Variant{Version: "2.2"}, Variant{Version: "2.3"}},
		"page":        {Variant{Version: "2.0"}, Variant{Version: "2.2"}, Variant{Version: "2.3"}},
		"sort":        {Variant{Version: "2.2"}, Variant{Version: "2.3"}},
		"sort-by":     {Variant{Version: "2.2"}, Variant{Version: "2.3"}},
		"type":        {Variant{Version: "2.0"}, Variant{Version: "2.2"}, Variant{Version: "2.3"}},
	}
	c := &cobra.Command{
		Use:   "history [domain-name]",
		Short: "Historical DNS records of a domain",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			if len(args) == 1 {
				if fl.Changed("domain-name") {
					return usagef("give the domain-name either as an argument or with --domain-name, not both")
				}
				pDomainName = args[0]
				set["domain-name"] = true
			}
			v, err := pickVariant(cmd, []string{"2.0", "2.2", "2.3"}, "2.3", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "2.0"}:
				if !changed("domain-name") {
					return usagef("--domain-name is required")
				}
				r := e.Client().DNSAPI.DnsHistorical(e.Ctx(cmd))
				r = r.DomainName(pDomainName)
				if changed("type") {
					r = r.Type_(pType)
				} else {
					r = r.Type_("all")
				}
				if changed("page") {
					r = r.Page(pPage)
				}
				if changed("format") {
					r = r.Format(pFormat)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			case Variant{Version: "2.2"}:
				if !changed("domain-name") {
					return usagef("--domain-name is required")
				}
				r := e.Client().DNSAPI.DnsHistoricalV22(e.Ctx(cmd))
				r = r.DomainName(pDomainName)
				if changed("type") {
					r = r.Type_(pType)
				} else {
					r = r.Type_("all")
				}
				if changed("page") {
					r = r.Page(pPage)
				}
				if changed("sort") {
					r = r.Sort(pSort)
				}
				if changed("sort-by") {
					r = r.SortBy(pSortBy)
				}
				if changed("format") {
					r = r.Format(pFormat)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			case Variant{Version: "2.3"}:
				if !changed("domain-name") {
					return usagef("--domain-name is required")
				}
				r := e.Client().DNSAPI.DnsHistoricalV23(e.Ctx(cmd))
				r = r.DomainName(pDomainName)
				if changed("type") {
					r = r.Type_(pType)
				} else {
					r = r.Type_("all")
				}
				if changed("page") {
					r = r.Page(pPage)
				}
				if changed("sort") {
					r = r.Sort(pSort)
				}
				if changed("sort-by") {
					r = r.SortBy(pSortBy)
				}
				if changed("format") {
					r = r.Format(pFormat)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVar(&apiVersion, "api-version", "2.3", "API version to call [2.0|2.2|2.3]")
	fs.StringVar(&pDomainName, "domain-name", "", "(alias --domain) (required)")
	fs.StringVar(&pFormat, "format", "json", "[json|xml]")
	fs.Int32Var(&pPage, "page", 1, "")
	fs.StringVar(&pSort, "sort", "", "Sort direction. Omit to leave the results unsorted. [asc|desc] (api-version 2.2, 2.3)")
	fs.StringVar(&pSortBy, "sort-by", "lastSeen", "Field to sort on. Only applies when sort is given. [firstSeen|lastSeen] (api-version 2.2, 2.3)")
	fs.StringVar(&pType, "type", "all", "")
	fs.SetNormalizeFunc(func(_ *pflag.FlagSet, name string) pflag.NormalizedName {
		switch name {
		case "domain":
			return "domain-name"
		}
		return pflag.NormalizedName(name)
	})
	return c
}
func cmdDnsLive(e *Env) *cobra.Command {
	var (
		apiVersion  string
		sample      bool
		output      string
		file        string
		yes         bool
		pDomainName string
		pFormat     string
		pIpAddress  string
		pType       string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"domain-name": {Variant{Version: "2.0"}},
		"format":      {Variant{Version: "2.0"}},
		"ip-address":  {Variant{Version: "2.0"}},
		"type":        {Variant{Version: "2.0"}},
	}
	c := &cobra.Command{
		Use:   "live [domain-name]",
		Short: "Live DNS records of a domain or IP",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			if len(args) == 1 {
				if fl.Changed("domain-name") {
					return usagef("give the domain-name either as an argument or with --domain-name, not both")
				}
				pDomainName = args[0]
				set["domain-name"] = true
			}
			v, err := pickVariant(cmd, []string{"2.0"}, "2.0", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "2.0"}:
				r := e.Client().DNSAPI.DnsLive(e.Ctx(cmd))
				if changed("domain-name") {
					r = r.DomainName(pDomainName)
				}
				if changed("ip-address") {
					r = r.IpAddress(pIpAddress)
				}
				if changed("type") {
					r = r.Type_(pType)
				} else {
					r = r.Type_("all")
				}
				if changed("format") {
					r = r.Format(pFormat)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVar(&pDomainName, "domain-name", "", "(alias --domain)")
	fs.StringVar(&pFormat, "format", "json", "[json|xml]")
	fs.StringVar(&pIpAddress, "ip-address", "", "Use for PTR lookups")
	fs.StringVar(&pType, "type", "all", "all or comma-separated: A,MX,NS,TXT,SOA,SPF,AAAA,CNAME")
	fs.SetNormalizeFunc(func(_ *pflag.FlagSet, name string) pflag.NormalizedName {
		switch name {
		case "domain":
			return "domain-name"
		}
		return pflag.NormalizedName(name)
	})
	return c
}
func cmdDnsReverse(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pExact     bool
		pFormat    string
		pPage      int32
		pSort      string
		pSortBy    string
		pType      string
		pValue     string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"exact":   {Variant{Version: "2.1"}, Variant{Version: "2.2"}, Variant{Version: "2.3"}},
		"format":  {Variant{Version: "2.1"}, Variant{Version: "2.2"}, Variant{Version: "2.3"}},
		"page":    {Variant{Version: "2.1"}, Variant{Version: "2.2"}, Variant{Version: "2.3"}},
		"sort":    {Variant{Version: "2.1"}, Variant{Version: "2.2"}, Variant{Version: "2.3"}},
		"sort-by": {Variant{Version: "2.2"}, Variant{Version: "2.3"}},
		"type":    {Variant{Version: "2.1"}, Variant{Version: "2.2"}, Variant{Version: "2.3"}},
		"value":   {Variant{Version: "2.1"}, Variant{Version: "2.2"}, Variant{Version: "2.3"}},
	}
	c := &cobra.Command{
		Use:   "reverse [value]",
		Short: "Find domains whose DNS records hold a value",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			if len(args) == 1 {
				if fl.Changed("value") {
					return usagef("give the value either as an argument or with --value, not both")
				}
				pValue = args[0]
				set["value"] = true
			}
			v, err := pickVariant(cmd, []string{"2.1", "2.2", "2.3"}, "2.3", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "2.1"}:
				if !changed("value") {
					return usagef("--value is required")
				}
				if !changed("type") {
					return usagef("--type is required")
				}
				r := e.Client().DNSAPI.DnsReverse(e.Ctx(cmd))
				r = r.Value(pValue)
				r = r.Type_(pType)
				if changed("exact") {
					r = r.Exact(pExact)
				}
				if changed("page") {
					r = r.Page(pPage)
				}
				if changed("format") {
					r = r.Format(pFormat)
				}
				if changed("sort") {
					r = r.Sort(pSort)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			case Variant{Version: "2.2"}:
				if !changed("value") {
					return usagef("--value is required")
				}
				if !changed("type") {
					return usagef("--type is required")
				}
				r := e.Client().DNSAPI.DnsReverseV22(e.Ctx(cmd))
				r = r.Value(pValue)
				r = r.Type_(pType)
				if changed("exact") {
					r = r.Exact(pExact)
				}
				if changed("page") {
					r = r.Page(pPage)
				}
				if changed("sort") {
					r = r.Sort(pSort)
				}
				if changed("sort-by") {
					r = r.SortBy(pSortBy)
				}
				if changed("format") {
					r = r.Format(pFormat)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			case Variant{Version: "2.3"}:
				if !changed("value") {
					return usagef("--value is required")
				}
				if !changed("type") {
					return usagef("--type is required")
				}
				r := e.Client().DNSAPI.DnsReverseV23(e.Ctx(cmd))
				r = r.Value(pValue)
				r = r.Type_(pType)
				if changed("exact") {
					r = r.Exact(pExact)
				}
				if changed("page") {
					r = r.Page(pPage)
				}
				if changed("sort") {
					r = r.Sort(pSort)
				}
				if changed("sort-by") {
					r = r.SortBy(pSortBy)
				}
				if changed("format") {
					r = r.Format(pFormat)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVar(&apiVersion, "api-version", "2.3", "API version to call [2.1|2.2|2.3]")
	fs.BoolVar(&pExact, "exact", false, "Set true to match value exactly. Defaults to false, where value is treated as a pattern and '*' matches any characters. Ignored for A and AAAA records, which always match the IP.")
	fs.StringVar(&pFormat, "format", "json", "[json|xml]")
	fs.Int32Var(&pPage, "page", 1, "")
	fs.StringVar(&pSort, "sort", "", "Sort direction. Omit to leave the results unsorted. [asc|desc]")
	fs.StringVar(&pSortBy, "sort-by", "lastSeen", "Field to sort on. Only applies when sort is given. [firstSeen|lastSeen] (api-version 2.2, 2.3)")
	fs.StringVar(&pType, "type", "", "[a|mx|cname|ns|aaaa|txt|soa] (required)")
	fs.StringVar(&pValue, "value", "", "IP, CIDR, or record value (required)")
	return c
}
func cmdDomainAvailabilityBulk(e *Env) *cobra.Command {
	var (
		apiVersion   string
		sample       bool
		output       string
		file         string
		yes          bool
		pDomain      string
		pDomainNames []string
		pFormat      string
		pTld         []string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"domain":       {Variant{Version: "2.0"}},
		"domain-names": {Variant{Version: "2.0"}},
		"format":       {Variant{Version: "2.0"}},
		"tld":          {Variant{Version: "2.0"}},
	}
	c := &cobra.Command{
		Use:   "bulk [value|-]",
		Short: "Check up to 100 domains",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"2.0"}, "2.0", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "2.0"}:
				r := e.Client().DomainAvailabilityAPI.BulkDomainAvailabilityV2(e.Ctx(cmd))
				if changed("domain") {
					r = r.Domain(pDomain)
				}
				if changed("format") {
					r = r.Format(pFormat)
				}
				var body whoisfreaks.BulkDomainAvailabilityRequest
				items, err := readList(cmd, pDomainNames, file, args, e.Stdin)
				if err != nil {
					return err
				}
				if len(items) > 0 {
					body.DomainNames = items
				}
				if changed("tld") {
					body.Tld = pTld
				}
				r = r.BulkDomainAvailabilityRequest(body)
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVar(&file, "file", "", "Read the values from this file, one per line")
	fs.StringVar(&pDomain, "domain", "", "Required for TLD-mode bulk check (base domain).")
	fs.StringSliceVar(&pDomainNames, "domain-names", nil, "Mode 1: list of full domain names. Cannot be used with tld. (alias --domains)")
	fs.StringVar(&pFormat, "format", "json", "[json|xml]")
	fs.StringSliceVar(&pTld, "tld", nil, "Mode 2: TLDs to check against the domain query param. Cannot be used with domainNames.")
	fs.SetNormalizeFunc(func(_ *pflag.FlagSet, name string) pflag.NormalizedName {
		switch name {
		case "domains":
			return "domain-names"
		}
		return pflag.NormalizedName(name)
	})
	return c
}
func cmdDomainAvailabilityCheck(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pCount     int32
		pDomain    string
		pFormat    string
		pSug       bool
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"count":  {Variant{Version: "2.0"}},
		"domain": {Variant{Version: "2.0"}},
		"format": {Variant{Version: "2.0"}},
		"sug":    {Variant{Version: "2.0"}},
	}
	c := &cobra.Command{
		Use:   "check [domain]",
		Short: "Check whether a domain is available",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			if len(args) == 1 {
				if fl.Changed("domain") {
					return usagef("give the domain either as an argument or with --domain, not both")
				}
				pDomain = args[0]
				set["domain"] = true
			}
			v, err := pickVariant(cmd, []string{"2.0"}, "2.0", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "2.0"}:
				if !changed("domain") {
					return usagef("--domain is required")
				}
				r := e.Client().DomainAvailabilityAPI.DomainAvailabilityV2(e.Ctx(cmd))
				r = r.Domain(pDomain)
				if changed("sug") {
					r = r.Sug(pSug)
				}
				if changed("count") {
					r = r.Count(pCount)
				}
				if changed("format") {
					r = r.Format(pFormat)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.Int32Var(&pCount, "count", 5, "Number of TLD suggestions to return when sug=true. Maximum is 100.")
	fs.StringVar(&pDomain, "domain", "", "The domain name to check (required)")
	fs.StringVar(&pFormat, "format", "json", "[json|xml]")
	fs.BoolVar(&pSug, "sug", false, "Whether to return TLD suggestions alongside the queried domain.")
	return c
}
func cmdDomainReputationCheck(e *Env) *cobra.Command {
	var (
		apiVersion  string
		sample      bool
		output      string
		file        string
		yes         bool
		pDomainName string
		pFormat     string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"domain-name": {Variant{Version: "1"}},
		"format":      {Variant{Version: "1"}},
	}
	c := &cobra.Command{
		Use:   "check [domain-name]",
		Short: "Reputation of a domain",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			if len(args) == 1 {
				if fl.Changed("domain-name") {
					return usagef("give the domain-name either as an argument or with --domain-name, not both")
				}
				pDomainName = args[0]
				set["domain-name"] = true
			}
			v, err := pickVariant(cmd, []string{"1"}, "1", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "1"}:
				if !changed("domain-name") {
					return usagef("--domain-name is required")
				}
				r := e.Client().DomainReputationAPI.DomainReputation(e.Ctx(cmd))
				r = r.DomainName(pDomainName)
				if changed("format") {
					r = r.Format(pFormat)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVar(&pDomainName, "domain-name", "", "The domain name to assess (alias --domain) (required)")
	fs.StringVar(&pFormat, "format", "json", "[json|xml]")
	fs.SetNormalizeFunc(func(_ *pflag.FlagSet, name string) pflag.NormalizedName {
		switch name {
		case "domain":
			return "domain-name"
		}
		return pflag.NormalizedName(name)
	})
	return c
}
func cmdGeolocationBulk(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pIps       []string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"ips": {Variant{Version: "1.0"}},
	}
	c := &cobra.Command{
		Use:   "bulk [value|-]",
		Short: "Geolocation of up to 100 IPs",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"1.0"}, "1.0", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "1.0"}:
				r := e.Client().GeolocationAPI.BulkGeolocation(e.Ctx(cmd))
				var body whoisfreaks.BulkGeolocationRequest
				items, err := readList(cmd, pIps, file, args, e.Stdin)
				if err != nil {
					return err
				}
				if len(items) == 0 {
					return usagef("give the values with --ips, --file, or - to read them from stdin")
				}
				if len(items) > 0 {
					body.Ips = items
				}
				r = r.BulkGeolocationRequest(body)
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVar(&file, "file", "", "Read the values from this file, one per line")
	fs.StringSliceVar(&pIps, "ips", nil, "(required)")
	return c
}
func cmdGeolocationLookup(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pIp        string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"ip": {Variant{Version: "1.0"}},
	}
	c := &cobra.Command{
		Use:   "lookup [ip]",
		Short: "Geolocation of an IP",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			if len(args) == 1 {
				if fl.Changed("ip") {
					return usagef("give the ip either as an argument or with --ip, not both")
				}
				pIp = args[0]
				set["ip"] = true
			}
			v, err := pickVariant(cmd, []string{"1.0"}, "1.0", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "1.0"}:
				if !changed("ip") {
					return usagef("--ip is required")
				}
				r := e.Client().GeolocationAPI.Geolocation(e.Ctx(cmd))
				r = r.Ip(pIp)
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVar(&pIp, "ip", "", "(required)")
	return c
}
func cmdIpReputationBulk(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pIps       []string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"ips": {Variant{Version: "1.0"}, Variant{Version: "2.0"}},
	}
	c := &cobra.Command{
		Use:   "bulk [value|-]",
		Short: "Reputation of up to 100 IPs",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"1.0", "2.0"}, "2.0", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "1.0"}:
				r := e.Client().IPReputationAPI.BulkIpReputation(e.Ctx(cmd))
				var body whoisfreaks.BulkGeolocationRequest
				items, err := readList(cmd, pIps, file, args, e.Stdin)
				if err != nil {
					return err
				}
				if len(items) == 0 {
					return usagef("give the values with --ips, --file, or - to read them from stdin")
				}
				if len(items) > 0 {
					body.Ips = items
				}
				r = r.BulkGeolocationRequest(body)
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			case Variant{Version: "2.0"}:
				r := e.Client().IPReputationAPI.BulkIpReputationV2(e.Ctx(cmd))
				var body whoisfreaks.BulkIpReputationV2Request
				items, err := readList(cmd, pIps, file, args, e.Stdin)
				if err != nil {
					return err
				}
				if len(items) == 0 {
					return usagef("give the values with --ips, --file, or - to read them from stdin")
				}
				if len(items) > 0 {
					body.Ips = items
				}
				r = r.BulkIpReputationV2Request(body)
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVar(&apiVersion, "api-version", "2.0", "API version to call [1.0|2.0]")
	fs.StringVar(&file, "file", "", "Read the values from this file, one per line")
	fs.StringSliceVar(&pIps, "ips", nil, "(required)")
	return c
}
func cmdIpReputationCheck(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pIp        string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"ip": {Variant{Version: "1.0"}, Variant{Version: "2.0"}},
	}
	c := &cobra.Command{
		Use:   "check [ip]",
		Short: "Reputation and security data of an IP",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			if len(args) == 1 {
				if fl.Changed("ip") {
					return usagef("give the ip either as an argument or with --ip, not both")
				}
				pIp = args[0]
				set["ip"] = true
			}
			v, err := pickVariant(cmd, []string{"1.0", "2.0"}, "2.0", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "1.0"}:
				if !changed("ip") {
					return usagef("--ip is required")
				}
				r := e.Client().IPReputationAPI.IpReputation(e.Ctx(cmd))
				r = r.Ip(pIp)
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			case Variant{Version: "2.0"}:
				if !changed("ip") {
					return usagef("--ip is required")
				}
				r := e.Client().IPReputationAPI.IpReputationV2(e.Ctx(cmd))
				r = r.Ip(pIp)
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVar(&apiVersion, "api-version", "2.0", "API version to call [1.0|2.0]")
	fs.StringVar(&pIp, "ip", "", "(required)")
	return c
}
func cmdIpWhoisLookup(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pFormat    string
		pIp        string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"format": {Variant{Version: "1.0"}},
		"ip":     {Variant{Version: "1.0"}},
	}
	c := &cobra.Command{
		Use:   "lookup [ip]",
		Short: "WHOIS of an IP",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			if len(args) == 1 {
				if fl.Changed("ip") {
					return usagef("give the ip either as an argument or with --ip, not both")
				}
				pIp = args[0]
				set["ip"] = true
			}
			v, err := pickVariant(cmd, []string{"1.0"}, "1.0", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "1.0"}:
				if !changed("ip") {
					return usagef("--ip is required")
				}
				r := e.Client().IPWHOISAPI.IpWhois(e.Ctx(cmd))
				r = r.Ip(pIp)
				if changed("format") {
					r = r.Format(pFormat)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVar(&pFormat, "format", "json", "[json|xml]")
	fs.StringVar(&pIp, "ip", "", "(required)")
	return c
}
func cmdSignupFraudCheck(e *Env) *cobra.Command {
	var (
		apiVersion  string
		sample      bool
		output      string
		file        string
		yes         bool
		pCountry    string
		pDeepSearch bool
		pEmail      string
		pIp         string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"country":     {Variant{Version: "1.0"}},
		"deep-search": {Variant{Version: "1.0"}},
		"email":       {Variant{Version: "1.0"}},
		"ip":          {Variant{Version: "1.0"}},
	}
	c := &cobra.Command{
		Use:   "check",
		Short: "Score a signup by email, IP and country",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"1.0"}, "1.0", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "1.0"}:
				if !changed("email") {
					return usagef("--email is required")
				}
				r := e.Client().SignupFraudDetectionAPI.SignupFraudCheck(e.Ctx(cmd))
				var body whoisfreaks.SignupFraudRequest
				if changed("country") {
					x := pCountry
					body.Country = &x
				}
				if changed("deep-search") {
					x := pDeepSearch
					body.DeepSearch = &x
				}
				if !changed("email") {
					return usagef("--email is required")
				}
				body.Email = pEmail
				if changed("ip") {
					x := pIp
					body.Ip = &x
				}
				r = r.SignupFraudRequest(body)
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVar(&pCountry, "country", "", "The country the user gave at signup, as a two-letter ISO 3166-1 code (case-insensitive; XK is accepted and UK is read as GB). When ip is also sent and the IP is in a different country, country_mismatch is added. Any other value returns 400.")
	fs.BoolVar(&pDeepSearch, "deep-search", false, "true also validates the mailbox itself for every domain (exists, catch-all, full). Takes up to 15 seconds instead of 5. Well-established providers such as Gmail and Outlook always get the mailbox check.")
	fs.StringVar(&pEmail, "email", "", "The email address typed into your signup form. An invalid address returns 400 and nothing is checked. (required)")
	fs.StringVar(&pIp, "ip", "", "The IP address the signup request came from, IPv4 or IPv6. Leave it out to skip the IP checks. Private and reserved IPs are not looked up (private_ip).")
	return c
}
func cmdSslLookup(e *Env) *cobra.Command {
	var (
		apiVersion  string
		sample      bool
		output      string
		file        string
		yes         bool
		pChain      bool
		pDomainName string
		pFormat     string
		pSslRaw     bool
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"chain":       {Variant{Version: "1.0"}, Variant{Version: "2.0"}},
		"domain-name": {Variant{Version: "1.0"}, Variant{Version: "2.0"}},
		"format":      {Variant{Version: "1.0"}, Variant{Version: "2.0"}},
		"ssl-raw":     {Variant{Version: "1.0"}, Variant{Version: "2.0"}},
	}
	c := &cobra.Command{
		Use:   "lookup [domain-name]",
		Short: "SSL certificate of a domain",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			if len(args) == 1 {
				if fl.Changed("domain-name") {
					return usagef("give the domain-name either as an argument or with --domain-name, not both")
				}
				pDomainName = args[0]
				set["domain-name"] = true
			}
			v, err := pickVariant(cmd, []string{"1.0", "2.0"}, "2.0", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "1.0"}:
				if !changed("domain-name") {
					return usagef("--domain-name is required")
				}
				r := e.Client().SSLAPI.SslLookup(e.Ctx(cmd))
				r = r.DomainName(pDomainName)
				if changed("chain") {
					r = r.Chain(pChain)
				}
				if changed("ssl-raw") {
					r = r.SslRaw(pSslRaw)
				}
				if changed("format") {
					r = r.Format(pFormat)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			case Variant{Version: "2.0"}:
				if !changed("domain-name") {
					return usagef("--domain-name is required")
				}
				r := e.Client().SSLAPI.SslLookupV2(e.Ctx(cmd))
				r = r.DomainName(pDomainName)
				if changed("chain") {
					r = r.Chain(pChain)
				}
				if changed("ssl-raw") {
					r = r.SslRaw(pSslRaw)
				}
				if changed("format") {
					r = r.Format(pFormat)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVar(&apiVersion, "api-version", "2.0", "API version to call [1.0|2.0]")
	fs.BoolVar(&pChain, "chain", false, "")
	fs.StringVar(&pDomainName, "domain-name", "", "(alias --domain) (required)")
	fs.StringVar(&pFormat, "format", "json", "[json|xml]")
	fs.BoolVar(&pSslRaw, "ssl-raw", false, "(alias --raw-cert)")
	fs.SetNormalizeFunc(func(_ *pflag.FlagSet, name string) pflag.NormalizedName {
		switch name {
		case "domain":
			return "domain-name"
		case "raw-cert":
			return "ssl-raw"
		}
		return pflag.NormalizedName(name)
	})
	return c
}
func cmdSubdomainsLookup(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pAfter     string
		pBefore    string
		pDomain    string
		pFormat    string
		pPage      int32
		pStatus    string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"after":  {Variant{Version: "1.0"}},
		"before": {Variant{Version: "1.0"}},
		"domain": {Variant{Version: "1.0"}},
		"format": {Variant{Version: "1.0"}},
		"page":   {Variant{Version: "1.0"}},
		"status": {Variant{Version: "1.0"}},
	}
	c := &cobra.Command{
		Use:   "lookup [domain]",
		Short: "Subdomains of a domain",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			if len(args) == 1 {
				if fl.Changed("domain") {
					return usagef("give the domain either as an argument or with --domain, not both")
				}
				pDomain = args[0]
				set["domain"] = true
			}
			v, err := pickVariant(cmd, []string{"1.0"}, "1.0", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "1.0"}:
				if !changed("domain") {
					return usagef("--domain is required")
				}
				if changed("after") {
					if err := checkDate("after", pAfter); err != nil {
						return err
					}
				}
				if changed("before") {
					if err := checkDate("before", pBefore); err != nil {
						return err
					}
				}
				r := e.Client().SubdomainsAPI.Subdomains(e.Ctx(cmd))
				r = r.Domain(pDomain)
				if changed("after") {
					r = r.After(pAfter)
				}
				if changed("before") {
					r = r.Before(pBefore)
				}
				if changed("status") {
					r = r.Status(pStatus)
				}
				if changed("page") {
					r = r.Page(pPage)
				}
				if changed("format") {
					r = r.Format(pFormat)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVar(&pAfter, "after", "", "")
	fs.StringVar(&pBefore, "before", "", "")
	fs.StringVar(&pDomain, "domain", "", "(required)")
	fs.StringVar(&pFormat, "format", "json", "[json|xml]")
	fs.Int32Var(&pPage, "page", 1, "")
	fs.StringVar(&pStatus, "status", "", "[active|inactive]")
	return c
}
func cmdTyposquattingDomains(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pKeyword   string
		pPageToken string
		pPattern   string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"keyword":    {Variant{Version: "3.0"}},
		"page-token": {Variant{Version: "3.0"}},
		"pattern":    {Variant{Version: "3.0"}},
	}
	c := &cobra.Command{
		Use:   "domains [keyword]",
		Short: "Registered look-alike domains of a keyword",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			if len(args) == 1 {
				if fl.Changed("keyword") {
					return usagef("give the keyword either as an argument or with --keyword, not both")
				}
				pKeyword = args[0]
				set["keyword"] = true
			}
			v, err := pickVariant(cmd, []string{"3.0"}, "3.0", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.0"}:
				r := e.Client().TyposquattingAPI.Typosquatting(e.Ctx(cmd))
				if changed("keyword") {
					r = r.Keyword(pKeyword)
				}
				if changed("pattern") {
					r = r.Pattern(pPattern)
				}
				if changed("page-token") {
					r = r.PageToken(pPageToken)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVar(&pKeyword, "keyword", "", "")
	fs.StringVar(&pPageToken, "page-token", "", "")
	fs.StringVar(&pPattern, "pattern", "", "")
	return c
}
func cmdTyposquattingSubdomains(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pFetchSize int32
		pKeyword   string
		pPageToken string
		pPattern   string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"fetch-size": {Variant{Version: "3.0"}},
		"keyword":    {Variant{Version: "3.0"}},
		"page-token": {Variant{Version: "3.0"}},
		"pattern":    {Variant{Version: "3.0"}},
	}
	c := &cobra.Command{
		Use:   "subdomains [keyword]",
		Short: "Look-alike subdomains of a keyword",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			if len(args) == 1 {
				if fl.Changed("keyword") {
					return usagef("give the keyword either as an argument or with --keyword, not both")
				}
				pKeyword = args[0]
				set["keyword"] = true
			}
			v, err := pickVariant(cmd, []string{"3.0"}, "3.0", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "3.0"}:
				r := e.Client().TyposquattingAPI.SubdomainTyposquatting(e.Ctx(cmd))
				if changed("keyword") {
					r = r.Keyword(pKeyword)
				}
				if changed("pattern") {
					r = r.Pattern(pPattern)
				}
				if changed("page-token") {
					r = r.PageToken(pPageToken)
				}
				if changed("fetch-size") {
					r = r.FetchSize(pFetchSize)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.Int32Var(&pFetchSize, "fetch-size", 100, "Subdomains per page. 100 when the parameter is left out, and values above 10000 are capped at 10000.")
	fs.StringVar(&pKeyword, "keyword", "", "Brand or label to find typo variants for. 3 to 63 characters, letters, digits and hyphens, a single label with no dots, and it cannot start or end with a hyphen.")
	fs.StringVar(&pPageToken, "page-token", "", "Token from nextPageToken in the previous response, needed from page 2 onward. Send it with the original keyword or pattern.")
	fs.StringVar(&pPattern, "pattern", "", "Wildcard search string, where '*' matches any characters and '?' matches one. At most 2 wildcards, at least 5 characters besides the wildcards, and no more than 63 characters in total.")
	return c
}
func cmdWhoisBulk(e *Env) *cobra.Command {
	var (
		apiVersion   string
		sample       bool
		output       string
		file         string
		yes          bool
		pDomainNames []string
		pFormat      string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"domain-names": {Variant{Version: "2.0"}},
		"format":       {Variant{Version: "2.0"}},
	}
	c := &cobra.Command{
		Use:   "bulk [value|-]",
		Short: "Live WHOIS for up to 100 domains",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"2.0"}, "2.0", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "2.0"}:
				r := e.Client().WHOISAPI.BulkWhois(e.Ctx(cmd))
				if changed("format") {
					r = r.Format(pFormat)
				}
				var body whoisfreaks.BulkWhoisRequest
				items, err := readList(cmd, pDomainNames, file, args, e.Stdin)
				if err != nil {
					return err
				}
				if len(items) == 0 {
					return usagef("give the values with --domain-names, --file, or - to read them from stdin")
				}
				if len(items) > 0 {
					body.DomainNames = items
				}
				r = r.BulkWhoisRequest(body)
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVar(&file, "file", "", "Read the values from this file, one per line")
	fs.StringSliceVar(&pDomainNames, "domain-names", nil, "(alias --domains) (required)")
	fs.StringVar(&pFormat, "format", "json", "[json|xml]")
	fs.SetNormalizeFunc(func(_ *pflag.FlagSet, name string) pflag.NormalizedName {
		switch name {
		case "domains":
			return "domain-names"
		}
		return pflag.NormalizedName(name)
	})
	return c
}
func cmdWhoisHistory(e *Env) *cobra.Command {
	var (
		apiVersion  string
		sample      bool
		output      string
		file        string
		yes         bool
		pDomainName string
		pFormat     string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"domain-name": {Variant{Version: "2.0"}},
		"format":      {Variant{Version: "2.0"}},
	}
	c := &cobra.Command{
		Use:   "history [domain-name]",
		Short: "Historical WHOIS records of a domain",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			if len(args) == 1 {
				if fl.Changed("domain-name") {
					return usagef("give the domain-name either as an argument or with --domain-name, not both")
				}
				pDomainName = args[0]
				set["domain-name"] = true
			}
			v, err := pickVariant(cmd, []string{"2.0"}, "2.0", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "2.0"}:
				if !changed("domain-name") {
					return usagef("--domain-name is required")
				}
				r := e.Client().WHOISAPI.WhoisHistory(e.Ctx(cmd))
				r = r.DomainName(pDomainName)
				if changed("format") {
					r = r.Format(pFormat)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVar(&pDomainName, "domain-name", "", "Domain to fetch historical WHOIS records for (alias --domain) (required)")
	fs.StringVar(&pFormat, "format", "", "[json|xml]")
	fs.SetNormalizeFunc(func(_ *pflag.FlagSet, name string) pflag.NormalizedName {
		switch name {
		case "domain":
			return "domain-name"
		}
		return pflag.NormalizedName(name)
	})
	return c
}
func cmdWhoisLive(e *Env) *cobra.Command {
	var (
		apiVersion  string
		sample      bool
		output      string
		file        string
		yes         bool
		pDomainName string
		pFormat     string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"domain-name": {Variant{Version: "2.0"}},
		"format":      {Variant{Version: "2.0"}},
	}
	c := &cobra.Command{
		Use:   "live [domain-name]",
		Short: "Live WHOIS for a domain",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			if len(args) == 1 {
				if fl.Changed("domain-name") {
					return usagef("give the domain-name either as an argument or with --domain-name, not both")
				}
				pDomainName = args[0]
				set["domain-name"] = true
			}
			v, err := pickVariant(cmd, []string{"2.0"}, "2.0", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "2.0"}:
				if !changed("domain-name") {
					return usagef("--domain-name is required")
				}
				r := e.Client().WHOISAPI.WhoisLive(e.Ctx(cmd))
				r = r.DomainName(pDomainName)
				if changed("format") {
					r = r.Format(pFormat)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVar(&pDomainName, "domain-name", "", "(alias --domain) (required)")
	fs.StringVar(&pFormat, "format", "json", "[json|xml]")
	fs.SetNormalizeFunc(func(_ *pflag.FlagSet, name string) pflag.NormalizedName {
		switch name {
		case "domain":
			return "domain-name"
		}
		return pflag.NormalizedName(name)
	})
	return c
}
func cmdWhoisReverse(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pCompany   string
		pEmail     string
		pExact     bool
		pFormat    string
		pIncludes  string
		pKeyword   string
		pMode      string
		pOwner     string
		pPage      int32
		pPageToken string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"company":    {Variant{Version: "2.0"}},
		"email":      {Variant{Version: "2.0"}, Variant{Version: "3.0"}},
		"exact":      {Variant{Version: "2.0"}},
		"format":     {Variant{Version: "2.0"}, Variant{Version: "3.0"}},
		"includes":   {Variant{Version: "3.0"}},
		"keyword":    {Variant{Version: "2.0"}},
		"mode":       {Variant{Version: "2.0"}},
		"owner":      {Variant{Version: "2.0"}},
		"page":       {Variant{Version: "2.0"}},
		"page-token": {Variant{Version: "3.0"}},
	}
	c := &cobra.Command{
		Use:   "reverse",
		Short: "Find domains by keyword, email, owner or company",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"2.0", "3.0"}, "2.0", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "2.0"}:
				r := e.Client().WHOISAPI.WhoisReverse(e.Ctx(cmd))
				if changed("keyword") {
					r = r.Keyword(pKeyword)
				}
				if changed("page") {
					r = r.Page(pPage)
				}
				if changed("format") {
					r = r.Format(pFormat)
				}
				if changed("email") {
					r = r.Email(pEmail)
				}
				if changed("owner") {
					r = r.Owner(pOwner)
				}
				if changed("company") {
					r = r.Company(pCompany)
				}
				if changed("mode") {
					r = r.Mode(pMode)
				}
				if changed("exact") {
					r = r.Exact(pExact)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			case Variant{Version: "3.0"}:
				if !changed("email") {
					return usagef("--email is required")
				}
				r := e.Client().WHOISAPI.WhoisReverseV3(e.Ctx(cmd))
				r = r.Email(pEmail)
				if changed("includes") {
					r = r.Includes(pIncludes)
				}
				if changed("page-token") {
					r = r.PageToken(pPageToken)
				}
				if changed("format") {
					r = r.Format(pFormat)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVar(&apiVersion, "api-version", "2.0", "API version to call [2.0|3.0]")
	fs.StringVar(&pCompany, "company", "", "Company name in the WHOIS record. Matched as a phrase unless exact is true. (api-version 2.0)")
	fs.StringVar(&pEmail, "email", "", "Email address in the WHOIS record, matched exactly or as a regex. (required with api-version 3.0)")
	fs.BoolVar(&pExact, "exact", false, "Set true to match keyword, owner or company exactly. Defaults to false. (api-version 2.0)")
	fs.StringVar(&pFormat, "format", "json", "[json|xml]")
	fs.StringVar(&pIncludes, "includes", "registrant", "Contact types an email search looks in: a comma-separated list of registrant, technical, admin and billing, or all. Defaults to registrant. (api-version 3.0)")
	fs.StringVar(&pKeyword, "keyword", "", "Domain keyword to search for. Matches every domain that contains it unless exact is true. (api-version 2.0)")
	fs.StringVar(&pMode, "mode", "default", "default returns each full WHOIS record. mini returns only num, domain_name, create_date, update_date, expiry_date and the registrant's name, email and company_name. [default|mini] (api-version 2.0)")
	fs.StringVar(&pOwner, "owner", "", "Owner (registrant) name in the WHOIS record. Matched as a phrase unless exact is true. (api-version 2.0)")
	fs.Int32Var(&pPage, "page", 0, "Page number (api-version 2.0)")
	fs.StringVar(&pPageToken, "page-token", "", "nextPageToken from the previous response. Leave out for the first page. (api-version 3.0)")
	return c
}
func cmdWhoisReverseCount(e *Env) *cobra.Command {
	var (
		apiVersion string
		sample     bool
		output     string
		file       string
		yes        bool
		pCompany   string
		pEmail     string
		pExact     bool
		pFormat    string
		pIncludes  string
		pKeyword   string
		pMode      string
		pOwner     string
	)
	_, _, _, _, _ = apiVersion, sample, output, file, yes
	allowed := map[string][]Variant{
		"company":  {Variant{Version: "2.0"}},
		"email":    {Variant{Version: "2.0"}},
		"exact":    {Variant{Version: "2.0"}},
		"format":   {Variant{Version: "2.0"}},
		"includes": {Variant{Version: "2.0"}},
		"keyword":  {Variant{Version: "2.0"}},
		"mode":     {Variant{Version: "2.0"}},
		"owner":    {Variant{Version: "2.0"}},
	}
	c := &cobra.Command{
		Use:   "reverse-count",
		Short: "Count the domains a reverse WHOIS search would return",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			set := map[string]bool{}
			changed := func(n string) bool { return set[n] || fl.Changed(n) }
			_ = changed
			v, err := pickVariant(cmd, []string{"2.0"}, "2.0", false)
			if err != nil {
				return err
			}
			if err := checkFlags(cmd, v, allowed); err != nil {
				return err
			}
			switch v {
			case Variant{Version: "2.0"}:
				r := e.Client().WHOISAPI.WhoisReverseCount(e.Ctx(cmd))
				if changed("keyword") {
					r = r.Keyword(pKeyword)
				}
				if changed("email") {
					r = r.Email(pEmail)
				}
				if changed("owner") {
					r = r.Owner(pOwner)
				}
				if changed("company") {
					r = r.Company(pCompany)
				}
				if changed("mode") {
					r = r.Mode(pMode)
				}
				if changed("exact") {
					r = r.Exact(pExact)
				}
				if changed("includes") {
					r = r.Includes(pIncludes)
				}
				if changed("format") {
					r = r.Format(pFormat)
				}
				rb, resp, err := r.ExecuteStream()
				return e.Print(rb, resp, err)
			}
			return usagef("unsupported combination of --api-version and --sample")
		},
	}
	fs := c.Flags()
	_ = fs
	fs.StringVar(&pCompany, "company", "", "Company name in the WHOIS record. Matched as a phrase unless exact is true.")
	fs.StringVar(&pEmail, "email", "", "Email address in the WHOIS record, matched exactly or with * as a wildcard.")
	fs.BoolVar(&pExact, "exact", false, "Set true to match keyword, owner or company exactly. Defaults to false.")
	fs.StringVar(&pFormat, "format", "json", "[json|xml]")
	fs.StringVar(&pIncludes, "includes", "registrant", "Contact types an email search looks in: a comma-separated list of registrant, technical, admin and billing, or all. Defaults to registrant. Not available with mode=mini.")
	fs.StringVar(&pKeyword, "keyword", "", "Domain keyword to search for. Matches every domain that contains it unless exact is true.")
	fs.StringVar(&pMode, "mode", "default", "Count with the same matching as the default or mini reverse WHOIS mode. In mini mode an email search looks in the registrant contact only. [default|mini]")
	fs.StringVar(&pOwner, "owner", "", "Owner (registrant) name in the WHOIS record. Matched as a phrase unless exact is true.")
	return c
}
