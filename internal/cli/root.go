package cli

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
)

const Version = "1.1.0"

type Env struct {
	Stdout  io.Writer
	Stderr  io.Writer
	Stdin   io.Reader
	Legacy  bool
	APIKey  string
	BaseURL string
	Raw     bool
}

func Main(args []string, stdout, stderr io.Writer, stdin io.Reader) int {
	if isLegacy(args) {
		return runLegacy(args, stdout, stderr, stdin)
	}
	e := &Env{Stdout: stdout, Stderr: stderr, Stdin: stdin}
	return e.execute(args)
}

func (e *Env) execute(args []string) int {
	root := newRoot(e)
	root.SetArgs(args)
	cmd, err := root.ExecuteC()
	if err == nil {
		return 0
	}
	var rt RuntimeError
	if errors.As(err, &rt) {
		return 1
	}
	fmt.Fprintf(e.Stderr, "Error: %s\n", err)
	if cmd == nil {
		cmd = root
	}
	fmt.Fprintf(e.Stderr, "Run '%s --help' for usage.\n", cmd.CommandPath())
	return 2
}

func newRoot(e *Env) *cobra.Command {
	root := &cobra.Command{
		Use:           "wf",
		Short:         "Command line client for the WhoisFreaks APIs",
		Version:       Version,
		Args:          cobra.NoArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			if !cmd.Flags().Changed("api-key") && e.APIKey == "" {
				e.APIKey = os.Getenv("WHOISFREAKS_API_KEY")
			}
			if !cmd.Flags().Changed("base-url") && e.BaseURL == "" {
				e.BaseURL = os.Getenv("WHOISFREAKS_BASE_URL")
			}
		},
	}
	root.SetOut(e.Stdout)
	root.SetErr(e.Stderr)
	root.SetIn(e.Stdin)
	root.CompletionOptions.DisableDefaultCmd = true
	if isTerminal(e.Stdout) {
		art := banner(useColour())
		root.SetVersionTemplate(art)
		help := root.HelpFunc()
		root.SetHelpFunc(func(c *cobra.Command, args []string) {
			if c == root {
				fmt.Fprint(c.OutOrStdout(), art)
			}
			help(c, args)
		})
	}
	pf := root.PersistentFlags()
	pf.StringVar(&e.APIKey, "api-key", e.APIKey, "API key (default: WHOISFREAKS_API_KEY)")
	pf.BoolVar(&e.Raw, "raw", e.Raw, "Print the response body unchanged")
	pf.StringVar(&e.BaseURL, "base-url", e.BaseURL, "Send requests to this base URL instead of the WhoisFreaks hosts")
	_ = pf.MarkHidden("base-url")
	addGenerated(root, e)
	return root
}
