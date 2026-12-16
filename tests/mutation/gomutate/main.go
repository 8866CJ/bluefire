// gomutate is a small mutation tester for Go packages (standard library only).
//
// It parses each non-test source file of the chosen packages, builds a list of
// mutants (negate an if condition, flip a comparison, && <-> ||, + <-> -,
// return true <-> false, delete a call statement), draws a seeded random
// sample, and for every mutant: copies the repository into a scratch
// directory, applies the one change, runs `go test` on the chosen test
// packages and records killed / survived / compile error / timeout.
//
// Score = killed / (killed + survived). Compile errors are not counted.
//
//	go run ./tests/mutation/gomutate -pkg internal/engine -tests ./internal/engine -n 150
//
// It never touches the working tree: every mutant lives in a temp copy.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type mutant struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Kind   string `json:"kind"`
	From   string `json:"from"`
	To     string `json:"to"`
	start  int
	end    int
	Result string `json:"result"`
	Func   string `json:"func"`
}

func main() {
	root := flag.String("root", ".", "repository root")
	pkgs := flag.String("pkg", "", "comma separated package dirs to mutate, relative to root")
	tests := flag.String("tests", "", "space separated go test package patterns")
	n := flag.Int("n", 150, "sample size (0 = all)")
	seed := flag.Int64("seed", 1, "sample seed")
	workers := flag.Int("workers", 6, "parallel workers")
	timeout := flag.Duration("timeout", 3*time.Minute, "per mutant go test timeout")
	out := flag.String("out", "", "write JSON result here")
	list := flag.Bool("list", false, "only count mutants")
	extra := flag.String("flags", "", "extra go test flags, e.g. -short")
	flag.Parse()
	absRoot, _ := filepath.Abs(*root)

	var all []mutant
	for _, p := range strings.Split(*pkgs, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		ms, err := enumerate(absRoot, p)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		all = append(all, ms...)
	}
	fmt.Printf("%d mutants available\n", len(all))
	if *list {
		kinds := map[string]int{}
		for _, m := range all {
			kinds[m.Kind]++
		}
		fmt.Println(kinds)
		return
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].File != all[j].File {
			return all[i].File < all[j].File
		}
		return all[i].start < all[j].start
	})
	r := rand.New(rand.NewSource(*seed))
	r.Shuffle(len(all), func(i, j int) { all[i], all[j] = all[j], all[i] })
	if *n > 0 && *n < len(all) {
		all = all[:*n]
	}

	// scratch copies, one per worker
	tmp, _ := os.MkdirTemp("", "gomutate")
	defer os.RemoveAll(tmp)
	dirs := make([]string, *workers)
	for i := range dirs {
		dirs[i] = filepath.Join(tmp, fmt.Sprint("w", i))
		if err := copyTree(absRoot, dirs[i]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	}
	// the unmutated tree must pass, otherwise survivors mean nothing
	if res := run(dirs[0], *tests, *timeout, *extra); res != "survived" {
		fmt.Fprintln(os.Stderr, "baseline tests do not pass:", res)
		os.Exit(3)
	}

	jobs := make(chan int)
	var wg sync.WaitGroup
	var mu sync.Mutex
	done := 0
	for w := 0; w < *workers; w++ {
		wg.Add(1)
		go func(dir string) {
			defer wg.Done()
			for i := range jobs {
				m := &all[i]
				path := filepath.Join(dir, m.File)
				orig, _ := os.ReadFile(path)
				mut := append(append(append([]byte{}, orig[:m.start]...), m.To...), orig[m.end:]...)
				os.WriteFile(path, mut, 0o644)
				m.Result = run(dir, *tests, *timeout, *extra)
				os.WriteFile(path, orig, 0o644)
				mu.Lock()
				done++
				if done%10 == 0 {
					fmt.Printf("  %d/%d\n", done, len(all))
				}
				mu.Unlock()
			}
		}(dirs[w])
	}
	for i := range all {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	count := map[string]int{}
	for _, m := range all {
		count[m.Result]++
	}
	killed := count["killed"] + count["timeout"]
	den := killed + count["survived"]
	score := 0.0
	if den > 0 {
		score = 100 * float64(killed) / float64(den)
	}
	fmt.Printf("sampled %d: killed %d, timeout %d, survived %d, compile-error %d => score %.1f%%\n",
		len(all), count["killed"], count["timeout"], count["survived"], count["compile"], score)
	if *out != "" {
		b, _ := json.MarshalIndent(map[string]any{"pkgs": *pkgs, "tests": *tests, "seed": *seed, "counts": count, "score": score, "mutants": all}, "", " ")
		os.WriteFile(*out, b, 0o644)
	}
}

func run(dir, tests string, timeout time.Duration, extra string) string {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	args := append([]string{"test", "-mod=vendor", "-count=1", "-failfast", "-timeout", (timeout - 10*time.Second).String()}, strings.Fields(extra)...)
	args = append(args, strings.Fields(tests)...)
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = dir
	var buf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &buf, &buf
	err := cmd.Run()
	if ctx.Err() != nil {
		return "timeout"
	}
	if err == nil {
		return "survived"
	}
	s := buf.String()
	if strings.Contains(s, "[build failed]") || strings.Contains(s, "[setup failed]") || strings.Contains(s, "panic: test timed out") && false {
		return "compile"
	}
	if strings.Contains(s, "test timed out") {
		return "timeout"
	}
	return "killed"
}

func enumerate(root, pkg string) ([]mutant, error) {
	dir := filepath.Join(root, pkg)
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []mutant
	for _, e := range ents {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		if ok, _ := build.Default.MatchFile(dir, name); !ok {
			continue // not compiled on this OS: a mutant there is untestable noise
		}
		path := filepath.Join(dir, name)
		src, _ := os.ReadFile(path)
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, src, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		rel := filepath.ToSlash(filepath.Join(pkg, name))
		off := func(p token.Pos) int { return fset.Position(p).Offset }
		add := func(kind string, from, to token.Pos, repl, fn string) {
			s, e := off(from), off(to)
			out = append(out, mutant{File: rel, Line: fset.Position(from).Line, Kind: kind,
				From: oneLine(string(src[s:e])), To: repl, start: s, end: e, Func: fn})
		}
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			fn := fd.Name.Name
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.IfStmt:
					cs, ce := off(x.Cond.Pos()), off(x.Cond.End())
					add("negate-if", x.Cond.Pos(), x.Cond.End(), "!("+string(src[cs:ce])+")", fn)
				case *ast.BinaryExpr:
					repl := map[token.Token]string{
						token.EQL: "!=", token.NEQ: "==", token.LSS: ">=", token.GTR: "<=",
						token.LEQ: ">", token.GEQ: "<", token.LAND: "||", token.LOR: "&&",
						token.ADD: "-", token.SUB: "+",
					}[x.Op]
					if repl == "" {
						return true
					}
					kind := "flip-op"
					if x.Op == token.LAND || x.Op == token.LOR {
						kind = "flip-logic"
					}
					add(kind, x.OpPos, x.OpPos+token.Pos(len(x.Op.String())), repl, fn)
				case *ast.ReturnStmt:
					if len(x.Results) == 1 {
						if id, ok := x.Results[0].(*ast.Ident); ok && (id.Name == "true" || id.Name == "false") {
							to := "true"
							if id.Name == "true" {
								to = "false"
							}
							add("flip-return", id.Pos(), id.End(), to, fn)
						}
					}
				case *ast.ExprStmt:
					if call, ok := x.X.(*ast.CallExpr); ok && deletable(call) {
						add("delete-call", x.Pos(), x.End(), "_ = 0", fn)
					}
				}
				return true
			})
		}
	}
	return out, nil
}

// deletable keeps out calls whose removal is not a behaviour change worth
// testing (logging, panics, closers on error paths).
func deletable(c *ast.CallExpr) bool {
	s := exprName(c.Fun)
	for _, skip := range []string{"panic", "log.", "fmt.Print", "fmt.Fprint", "Close", "Unlock", "Done", "Stdout", "os.Exit", "t.", "b.", "defer"} {
		if strings.Contains(s, skip) {
			return false
		}
	}
	return true
}

func exprName(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		return exprName(x.X) + "." + x.Sel.Name
	}
	return ""
}

func oneLine(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > 90 {
		s = s[:90] + "..."
	}
	return s
}

func copyTree(src, dst string) error {
	return filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if info.IsDir() {
			if rel == ".git" || rel == "web" && false {
				return filepath.SkipDir
			}
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), b, 0o644)
	})
}
