// Command ptree renders a filtered process tree from procfs.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/olgaek08/ptree-cli/internal/proctree"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "ptree: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("ptree", flag.ContinueOnError)
	flags.SetOutput(out)
	name := flags.String("name", "", "case-insensitive substring matched against process names")
	depth := flags.Int("depth", 3, "levels kept below the root pid; -1 keeps everything")
	rootPID := flags.Int("root-pid", 1, "pid the tree is rooted at")
	procRoot := flags.String("proc", "/proc", "procfs mount point")
	asJSON := flags.Bool("json", false, "emit the filtered tree as JSON")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *depth < -1 {
		return fmt.Errorf("depth %d: must be -1 or greater", *depth)
	}
	procs, err := proctree.Snapshot(*procRoot)
	if err != nil {
		return err
	}
	tree, err := proctree.BuildTree(procs, *rootPID)
	if err != nil {
		return err
	}
	filtered := proctree.Filter(tree, *name, *depth)
	if filtered == nil {
		return fmt.Errorf("no process names matched %q", *name)
	}
	if *asJSON {
		encoder := json.NewEncoder(out)
		encoder.SetIndent("", "  ")
		return encoder.Encode(filtered)
	}
	return proctree.Render(out, filtered)
}
