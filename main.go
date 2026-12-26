// Command yup-tee copies its input to files.
package main

import (
	"slices"

	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-tee"
)

// version is the version of the program. The release sets it with the linker flag
// -X main.version.
var version = "dev"

const synopsis = `tee [OPTION]... [FILE]...

Copy standard input to each FILE, and also to standard output.`

func program() cli.Program[command.Settings] {
	return cli.Program[command.Settings]{
		Name:     "tee",
		Summary:  "read from standard input and write to standard output and files",
		Synopsis: synopsis,
		Build:    build,
		Flags: []cli.Flag[command.Settings]{
			cli.Bool("append", "a", "append to the given FILEs, do not overwrite", command.TeeAppend),
		},
	}
}

// build copies the standard input to the files.
func build(inv cli.Invocation[command.Settings]) (cli.Source, cli.Command, error) {
	options := slices.Concat(inv.Options, []command.Option{command.TeeFs{Fs: inv.Fs}})
	for _, operand := range inv.Operands {
		options = append(options, command.TeeFile(operand))
	}
	return cli.Lines(inv.Stdin), command.Tee(options...), nil
}

func main() { cli.Main(program(), version, cli.ThisProcess()) }
