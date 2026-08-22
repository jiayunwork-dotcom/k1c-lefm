// Command k1c-lefm assesses a mode I crack under remote tension: given
// an assessment file with the crack geometry, the applied stress and
// the fracture toughness it prints the stress intensity factor KI,
// the safety factor KI/KIC, the stability verdict and the critical
// crack length a_c.
package main

import (
	"flag"
	"fmt"
	"os"

	"k1c-lefm/internal/cli"
)

// version is reported by the -version flag.
const version = "k1c-lefm 1.0.0"

const usage = `k1c-lefm: mode I fracture mechanics assessment (KI = Y*sigma*sqrt(pi*a)).

Subcommands:
  ki <input.json>      evaluate KI, KI/KIC, stability and a_c
  checks <input.json>  run the cross-rule self checks on an assessment
  scan <input.json>    scan KI over the crack length axis
  compare <a> <b>      compare two assessment files
  design <in> <n>      allowed stress and required KIC for target n
  pinned <input.json>  print KI, ratio, stability and a_c on one line
  help                 show this help and the input field reference

The input JSON has the form:

  {
    "name": "center crack in a wide plate",
    "crack": {"type": "center", "a": 0.01, "width": 0.2},
    "loading": {"sigma": 200.0},
    "kic": 50.0,
    "plane_strain": {"thickness": 0.012, "sigma_ys": 400.0}
  }

crack.type is "center" (Y = 1) or "edge" (Y = 1.12); an explicit
crack.y overrides the default. sigma and KIC are in MPa / MPa sqrt(m),
all lengths in metres. Negative or zero stress, crack length, geometry
factor or toughness, and a crack length reaching the half plate width,
are rejected with a plain message on stderr and a non-zero exit.

Examples:
  k1c-lefm ki example/center-crack.json
  k1c-lefm checks example/center-crack.json
  k1c-lefm scan example/edge-crack.json
  k1c-lefm pinned example/edge-crack.json
`

func main() {
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Usage = func() { fmt.Fprint(os.Stderr, usage) }
	flag.Parse()

	if *showVersion {
		fmt.Println(version)
		return
	}

	args := flag.Args()
	if len(args) < 1 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(cli.ExitUsage)
	}

	var err error
	switch args[0] {
	case "ki":
		err = cli.RunKI(os.Stdout, args[1:])
	case "checks":
		err = cli.RunChecks(os.Stdout, args[1:])
	case "scan":
		err = cli.RunScan(os.Stdout, args[1:])
	case "compare":
		err = cli.RunCompare(os.Stdout, args[1:])
	case "design":
		err = cli.RunDesign(os.Stdout, args[1:])
	case "pinned":
		err = cli.RunPinned(os.Stdout, args[1:])
	case "help", "-h", "--help":
		if len(args) > 1 && args[1] == "fields" {
			err = cli.RunHelp(os.Stdout)
		} else {
			fmt.Print(usage)
		}
		return
	default:
		fmt.Fprintf(os.Stderr, "k1c-lefm: unknown command %q\n\n%s", args[0], usage)
		os.Exit(cli.ExitUsage)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "k1c-lefm: %s\n", cli.SolveMessage(err))
		os.Exit(cli.ExitCodeFor(err))
	}
}
