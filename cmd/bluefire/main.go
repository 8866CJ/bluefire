// Command bluefire validates scenarios, plans and applies builds, and hosts
// the builder UI, scoreboard and coverage tools.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"bluefire/internal/build"
	"bluefire/internal/check"
	_ "bluefire/internal/checks"
	"bluefire/internal/docs"
	"bluefire/internal/engine"
	"bluefire/internal/host"
	"bluefire/internal/scenario"
	"bluefire/internal/seal"
)

var version = "0.1.0"

type command struct {
	name, args, help string
	run              func(args []string) int
}

var commands []command

func init() {
	commands = append(commands,
		command{"validate", "<scenario.yaml> [--seed N] [--json]", "check a scenario file and report every problem with file:line:col", cmdValidate},
		command{"plan", "<scenario.yaml> [--seed N]", "dry run: list every change a build would make", cmdPlan},
		command{"build", "<scenario.yaml> [--seed N] [--apply] [--engine PATH] [--out DIR] [--debug-pass P] [--keep-tools]", "apply a scenario to this practice VM (dry run unless --apply)", cmdBuild},
		command{"revert", "", "undo a build on this machine", cmdRevert},
		command{"readme", "<scenario.yaml> [--seed N] [--format html|md]", "print the README competitors will see", cmdReadme},
		command{"key", "<scenario.yaml> [--seed N] [--format html|md]", "print the answer key", cmdKey},
		command{"schema", "", "print the JSON Schema for scenario files", func([]string) int { os.Stdout.Write(scenario.SchemaJSON()); return 0 }},
		command{"types", "[--markdown]", "list check types and their parameters", cmdTypes},
		command{"selftest", "[--only PREFIX]", "run every check module's lifecycle on this (disposable) machine", cmdSelftest},
		command{"version", "", "print the version", func([]string) int { fmt.Println("bluefire", version); return 0 }},
	)
}

func main() {
	if len(os.Args) < 2 || os.Args[1] == "help" || os.Args[1] == "-h" || os.Args[1] == "--help" {
		usage()
		return
	}
	for _, c := range commands {
		if c.name == os.Args[1] {
			os.Exit(c.run(os.Args[2:]))
		}
	}
	fmt.Fprintf(os.Stderr, "bluefire: unknown command %q\n\n", os.Args[1])
	usage()
	os.Exit(2)
}

func usage() {
	fmt.Println("Bluefire " + version + " — practice image builder and scoring engine\n\nUsage: bluefire <command> [arguments]\n")
	sort.SliceStable(commands, func(i, j int) bool { return false })
	for _, c := range commands {
		fmt.Printf("  %-10s %s\n             %s\n", c.name, c.args, c.help)
	}
}

// parse splits flags from the positional arguments, wherever they appear.
func parse(fs *flag.FlagSet, args []string) []string {
	var pos []string
	for len(args) > 0 {
		fs.Parse(args)
		if fs.NArg() == 0 {
			break
		}
		pos = append(pos, fs.Arg(0))
		args = fs.Args()[1:]
	}
	return pos
}

type seedFlag struct{ v *int64 }

func (s *seedFlag) String() string { return "" }
func (s *seedFlag) Set(x string) error {
	var n int64
	if _, err := fmt.Sscan(x, &n); err != nil {
		return fmt.Errorf("seed must be an integer")
	}
	s.v = &n
	return nil
}

// load reads and resolves a scenario, printing diagnostics to stderr.
func load(path string, seed *int64) (*scenario.Resolved, []scenario.Diag, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "bluefire:", err)
		return nil, nil, false
	}
	res, diags := scenario.Load(path, data, seed)
	return res, diags, res != nil
}

func printDiags(diags []scenario.Diag) {
	for _, d := range diags {
		fmt.Fprintln(os.Stderr, d)
	}
}

func need(pos []string, what string) bool {
	if len(pos) != 1 {
		fmt.Fprintln(os.Stderr, "bluefire: expected exactly one "+what)
		return false
	}
	return true
}

func cmdValidate(args []string) int {
	fs := flag.NewFlagSet("validate", flag.ExitOnError)
	var seed seedFlag
	fs.Var(&seed, "seed", "seed to resolve with")
	asJSON := fs.Bool("json", false, "print diagnostics as JSON")
	pos := parse(fs, args)
	if !need(pos, "scenario file") {
		return 2
	}
	res, diags, ok := load(pos[0], seed.v)
	if *asJSON {
		if diags == nil {
			diags = []scenario.Diag{}
		}
		json.NewEncoder(os.Stdout).Encode(diags)
	} else {
		printDiags(diags)
	}
	if !ok {
		n := 0
		for _, d := range diags {
			if !d.Warning {
				n++
			}
		}
		fmt.Fprintf(os.Stderr, "%s: %d error(s). Nothing was changed.\n", pos[0], n)
		return 1
	}
	if !*asJSON {
		fmt.Printf("%s: OK — %d checks (seed %d), maximum score %d\n", pos[0], len(res.Checks), res.Seed, res.MaxPoints())
	}
	return 0
}

func printPlan(res *scenario.Resolved) {
	fmt.Printf("Plan for %q (%s, seed %d)\n", res.Scenario.Name, res.Scenario.Target.OS, res.Seed)
	fmt.Printf("  accounts: ensure (you) %s", res.Scenario.You.Name)
	for _, a := range res.Scenario.Users.Admins {
		fmt.Printf(", admin %s (password set from scenario)", a.Name)
	}
	for _, u := range res.Scenario.Users.Standard {
		fmt.Printf(", user %s", u)
	}
	fmt.Println()
	for _, l := range res.Plan() {
		tag := fmt.Sprintf("%+d", l.Points)
		if l.Group != "" {
			tag = "group " + l.Group
		}
		auto := ""
		if l.Auto {
			auto = " [auto]"
		}
		fmt.Printf("  %-34s %-24s %s%s\n", l.ID, l.Type, tag, auto)
		for _, c := range l.Changes {
			fmt.Printf("      - %s\n", c)
		}
	}
	fmt.Printf("  then: write README to the desktop, install and start the scoring engine, remove build traces\n")
	fmt.Printf("  total: %d checks, maximum score %d\n", len(res.Checks), res.MaxPoints())
}

func cmdPlan(args []string) int {
	fs := flag.NewFlagSet("plan", flag.ExitOnError)
	var seed seedFlag
	fs.Var(&seed, "seed", "seed to resolve with")
	pos := parse(fs, args)
	if !need(pos, "scenario file") {
		return 2
	}
	res, diags, ok := load(pos[0], seed.v)
	printDiags(diags)
	if !ok {
		return 1
	}
	printPlan(res)
	return 0
}

func docCmd(name string, md, htm func(*scenario.Resolved) string) func([]string) int {
	return func(args []string) int {
		fs := flag.NewFlagSet(name, flag.ExitOnError)
		var seed seedFlag
		fs.Var(&seed, "seed", "seed to resolve with")
		format := fs.String("format", "md", "md or html")
		pos := parse(fs, args)
		if !need(pos, "scenario file") {
			return 2
		}
		res, diags, ok := load(pos[0], seed.v)
		printDiags(diags)
		if !ok {
			return 1
		}
		if *format == "html" {
			fmt.Print(htm(res))
		} else {
			fmt.Print(md(res))
		}
		return 0
	}
}

func cmdReadme(a []string) int { return docCmd("readme", docs.ReadmeMarkdown, docs.ReadmeHTML)(a) }
func cmdKey(a []string) int    { return docCmd("key", docs.AnswerKeyMarkdown, docs.AnswerKeyHTML)(a) }

func writeDocs(dir string, res *scenario.Resolved) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for name, body := range map[string]string{"README.md": docs.ReadmeMarkdown(res), "README.html": docs.ReadmeHTML(res),
		"answer-key.md": docs.AnswerKeyMarkdown(res), "answer-key.html": docs.AnswerKeyHTML(res)} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			return err
		}
	}
	return nil
}

func cmdBuild(args []string) int {
	fs := flag.NewFlagSet("build", flag.ExitOnError)
	var seed seedFlag
	fs.Var(&seed, "seed", "seed to resolve with")
	apply := fs.Bool("apply", false, "actually change this machine (default: dry run)")
	enginePath := fs.String("engine", "", "path to the bluefire-engine binary (default: next to bluefire)")
	out := fs.String("out", "", "directory OUTSIDE the image (shared folder, USB) for README and answer key")
	debugPass := fs.String("debug-pass", "", "passphrase that unlocks the engine's debug view (off when empty)")
	keep := fs.Bool("keep-tools", false, "do not delete the scenario file, this binary, histories or logs")
	pos := parse(fs, args)
	if !need(pos, "scenario file") {
		return 2
	}
	res, diags, ok := load(pos[0], seed.v)
	printDiags(diags)
	if !ok {
		fmt.Fprintln(os.Stderr, "Scenario is invalid. Nothing was changed.")
		return 1
	}
	printPlan(res)
	if !*apply {
		fmt.Println("\nDry run only. Inside the practice VM, re-run with --apply to make these changes.")
		return 0
	}
	if family := scenario.OSFamily(res.Scenario.Target.OS); family != runtime.GOOS {
		fmt.Fprintf(os.Stderr, "bluefire: scenario targets %s but this machine runs %s\n", res.Scenario.Target.OS, runtime.GOOS)
		return 1
	}
	self, _ := os.Executable()
	if *enginePath == "" {
		name := "bluefire-engine"
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		*enginePath = filepath.Join(filepath.Dir(self), name)
	}
	bin, err := os.ReadFile(*enginePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "bluefire: cannot read the engine binary: %v (use --engine)\n", err)
		return 1
	}
	h := host.Local()
	cache := res.Scenario.Packages.DebCache
	if runtime.GOOS == "windows" {
		cache = res.Scenario.Packages.MSICache
	}
	if cache != "" {
		if !filepath.IsAbs(cache) {
			cache = filepath.Join(filepath.Dir(pos[0]), cache)
		}
		cache, _ = filepath.Abs(cache)
		if c, ok := h.(interface{ SetPkgCache(string) }); ok {
			c.SetPkgCache(cache)
		}
		fmt.Println("Packages will be installed only from", cache)
	}
	o := build.Options{EngineBin: seal.StripTrailer(bin), Paths: engine.DefaultPaths(runtime.GOOS), DebugPass: *debugPass, KeepTools: *keep, Log: os.Stdout}
	if !*keep {
		abs, _ := filepath.Abs(pos[0])
		o.Cleanup = []string{abs, self, *enginePath}
	}
	if *out != "" {
		if err := writeDocs(*out, res); err != nil {
			fmt.Fprintln(os.Stderr, "bluefire: writing documents:", err)
			return 1
		}
	}
	if _, err := build.Apply(res, h, o); err != nil {
		fmt.Fprintln(os.Stderr, "bluefire: build failed:", err)
		return 1
	}
	fmt.Printf("\nBuilt %q with seed %d: %d checks, maximum score %d.\n", res.Scenario.Name, res.Seed, len(res.Checks), res.MaxPoints())
	if *out != "" {
		fmt.Println("README and answer key written to", *out)
	} else {
		fmt.Printf("Answer key: run `bluefire key %s --seed %d` on your own machine (it is not stored on the image).\n", filepath.Base(pos[0]), res.Seed)
	}
	return 0
}

func cmdRevert(args []string) int {
	p := engine.DefaultPaths(runtime.GOOS)
	secret, err := seal.LoadSecret(p.Engine, p.ID)
	if err != nil {
		fmt.Fprintln(os.Stderr, "bluefire: no Bluefire image found here:", err)
		return 1
	}
	blob, err := os.ReadFile(p.Bundle)
	if err != nil {
		fmt.Fprintln(os.Stderr, "bluefire:", err)
		return 1
	}
	b, err := seal.OpenBundle(secret, blob)
	if err != nil {
		fmt.Fprintln(os.Stderr, "bluefire:", err)
		return 1
	}
	errs := build.Revert(host.Local(), p, b, os.Stdout)
	for _, e := range errs {
		fmt.Fprintln(os.Stderr, "revert:", e)
	}
	if len(errs) > 0 {
		return 1
	}
	fmt.Println("Reverted.")
	return 0
}

func cmdTypes(args []string) int {
	fs := flag.NewFlagSet("types", flag.ExitOnError)
	md := fs.Bool("markdown", false, "emit docs/CHECKS.md")
	fs.Parse(args)
	cat := ""
	if *md {
		fmt.Println("# Check catalog\n\nGenerated by `bluefire types --markdown`. Do not edit by hand.")
	}
	for _, t := range check.Types() {
		if t.Category != cat {
			cat = t.Category
			if *md {
				fmt.Printf("\n## %s\n", cat)
			} else {
				fmt.Printf("\n%s\n", strings.ToUpper(cat))
			}
		}
		kind := "scored"
		if t.Penalty {
			kind = "penalty"
		}
		if *md {
			fmt.Printf("\n### `%s`\n\n%s\n\n- Kind: %s · OS: %s\n", t.Name, t.Summary, kind, strings.Join(t.OS, ", "))
			for _, p := range t.Params {
				req := ""
				if p.Required {
					req = ", required"
				}
				extra := ""
				if len(p.Enum) > 0 {
					extra = " One of: `" + strings.Join(p.Enum, "`, `") + "`."
				}
				if p.Default != nil {
					extra += fmt.Sprintf(" Default: `%v`.", p.Default)
				}
				fmt.Printf("- `%s` (%s%s): %s%s\n", p.Name, p.Kind, req, p.Help, extra)
			}
		} else {
			fmt.Printf("  %-28s %-8s %-14s %s\n", t.Name, kind, strings.Join(t.OS, ","), t.Summary)
		}
	}
	return 0
}

func cmdSelftest(args []string) int {
	fs := flag.NewFlagSet("selftest", flag.ExitOnError)
	only := fs.String("only", "", "only run types whose name starts with this")
	cache := fs.String("deb-cache", "", "install packages only from this directory")
	fs.Parse(args)
	h := host.Local()
	if !host.Exists(h, build.Marker(runtime.GOOS)) {
		fmt.Fprintf(os.Stderr, "bluefire: refusing to run: %s does not exist. selftest plants and removes real vulnerabilities; run it only in a disposable VM or container.\n", build.Marker(runtime.GOOS))
		return 1
	}
	if c, ok := h.(interface{ SetPkgCache(string) }); ok && *cache != "" {
		c.SetPkgCache(*cache)
	}
	// The fixtures assume the default facts' accounts exist.
	f := check.DefaultFacts(runtime.GOOS)
	for _, u := range append([]string{f.You, f.Admins[0].Name}, f.Users...) {
		if _, ok := host.FindUser(h, u); !ok {
			if err := h.UserAdd(host.UserSpec{Name: u, UID: -1}); err != nil {
				fmt.Fprintln(os.Stderr, "bluefire: preparing accounts:", err)
				return 1
			}
			h.SetPassword(u, "Start#"+u+"1", "selftestsalt")
		}
	}
	for _, u := range []string{f.You, f.Admins[0].Name} {
		if !host.IsAdmin(h, u) {
			h.GroupAddMember(host.AdminGroup(h), u)
		}
	}
	pass, fail, skip := 0, 0, 0
	for _, t := range check.Types() {
		if !t.Supports(runtime.GOOS) || !strings.HasPrefix(t.Name, *only) {
			continue
		}
		for _, fx := range t.Fixtures {
			if fx.OS != "" && fx.OS != runtime.GOOS {
				continue
			}
			name := t.Name + "/" + fx.Name
			if fx.FakeOnly {
				fmt.Printf("SKIP  %s (fixture cannot run on a real host)\n", name)
				skip++
				continue
			}
			if err := check.Lifecycle(t, fx, h, nil); err != nil {
				fmt.Printf("FAIL  %s: %v\n", name, err)
				fail++
			} else {
				fmt.Printf("PASS  %s\n", name)
				pass++
			}
		}
	}
	fmt.Printf("\nselftest on %s %s: %d passed, %d failed, %d skipped\n", h.Distro().ID, h.Distro().Version, pass, fail, skip)
	if fail > 0 {
		return 1
	}
	return 0
}
