package languages

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os/exec"

	"github.com/judgenot0/judge-deamon/structs"
)

// compileInBox runs a compiler or syntax check inside the sandbox, like Run does with the program.
// Source code can tell a compiler to read any file, so outside the sandbox it could copy the engine's .env.
// The paths in args are relative to the box.
func compileInBox(ctx context.Context, boxId int, submission *structs.Submission, compiler string, args ...string) (structs.Verdict, error) {
	compilerPath, err := exec.LookPath(compiler)
	if err != nil {
		log.Printf("Compiler not found: %v", err)
		return structs.Verdict{Submission: submission, Result: "ie"}, err
	}

	isolateArgs := append([]string{
		fmt.Sprintf("--box-id=%d", boxId),
		"--cg",
		"--processes=16",
		"--time=30",
		"--wall-time=60",
		"--fsize=65536",
		"--cg-mem=1048576",
		// gcc and python3 can be links into this folder
		"--dir=/etc/alternatives:maybe",
		"--env=PATH=/usr/local/bin:/usr/bin:/bin",
		"--run",
		"--",
		compilerPath,
	}, args...)

	output, err := exec.CommandContext(ctx, "isolate", isolateArgs...).CombinedOutput()
	if err == nil {
		return structs.Verdict{}, nil
	}

	// isolate exits with 1 when the compiler fails or hits a limit. Anything else is a problem of the sandbox.
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
		log.Printf("Compilation error: %v, output: %s", err, string(output))
		return structs.Verdict{Submission: submission, Result: "ce"}, errors.New("compilation error")
	}

	log.Printf("Error compiling in sandbox %d: %v, output: %s", boxId, err, string(output))
	return structs.Verdict{Submission: submission, Result: "ie"}, errors.New("sandbox error")
}
