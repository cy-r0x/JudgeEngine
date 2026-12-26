package languages

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/judgenot0/judge-deamon/handlers"
	"github.com/judgenot0/judge-deamon/structs"
)

type Python struct {
}

func (p *Python) Compile(ctx context.Context, boxId int, submission *structs.Submission) (structs.Verdict, error) {
	code := submission.SourceCode
	boxPath := fmt.Sprintf("/var/local/lib/isolate/%d/box/", boxId)

	pyFilePath := filepath.Join(boxPath, "main.py")
	if err := os.WriteFile(pyFilePath, []byte(code), 0644); err != nil {
		log.Printf("Error writing code to file: %v", err)
		return structs.Verdict{}, err
	}

	output, err := exec.CommandContext(ctx, "/usr/bin/python3", "-m", "py_compile", pyFilePath).CombinedOutput()
	if err != nil {
		log.Printf("Python syntax error: %v, output: %s", err, string(output))
		return structs.Verdict{
			Submission: submission,
			Result:     "ce",
			MaxTime:    nil,
			MaxRSS:     nil,
		}, errors.New("compilation error")
	}

	return structs.Verdict{}, nil
}

func (p *Python) Run(ctx context.Context, boxId int, submission *structs.Submission, handler *handlers.Handler) structs.Verdict {
	boxPath := fmt.Sprintf("/var/local/lib/isolate/%d/box/", boxId)

	var maxTime float32
	var maxRSS float32
	finalResult := "ac"

	// Files the judge relies on stay outside the box, where the submission cannot read or replace them
	judgePath, err := os.MkdirTemp("", "judge-")
	if err != nil {
		log.Printf("Error creating judge directory: %v", err)
		return structs.Verdict{
			Submission: submission,
			Result:     "ie",
			MaxTime:    nil,
			MaxRSS:     nil,
		}
	}
	defer os.RemoveAll(judgePath)

	inputPath := filepath.Join(boxPath, "in.txt")
	expectedOutputPath := filepath.Join(judgePath, "expOut.txt")
	outputPath := filepath.Join(boxPath, "out.txt")
	metaPath := filepath.Join(judgePath, "meta.txt")

	memLimit := submission.MemoryLimit * 1024

	for _, test := range submission.Testcases {
		input := test.Input
		output := test.ExpectedOutput

		if err := os.WriteFile(inputPath, []byte(input), 0644); err != nil {
			log.Printf("Error writing input file: %v", err)
			finalResult = "ie"
			break
		}

		if err := os.WriteFile(expectedOutputPath, []byte(output), 0644); err != nil {
			log.Printf("Error writing expected output file: %v", err)
			finalResult = "ie"
			break
		}

		if err := os.WriteFile(outputPath, []byte(""), 0644); err != nil {
			log.Printf("Error writing output file: %v", err)
			finalResult = "ie"
			break
		}

		isolateCmd := exec.CommandContext(ctx, "isolate",
			fmt.Sprintf("--box-id=%d", boxId),
			"--cg",
			"--stdin=in.txt",
			"--stdout=out.txt",
			fmt.Sprintf("--time=%.3f", submission.TimeLimit),
			fmt.Sprintf("--wall-time=%.3f", (submission.TimeLimit)*1.5),
			"--fsize=10240",
			fmt.Sprintf("--cg-mem=%d", int(memLimit)),
			fmt.Sprintf("--meta=%s", metaPath),
			"--run",
			"--",
			"/usr/bin/python3",
			"main.py",
		)

		_ = isolateCmd.Run()

		switch submission.CheckerType {
		case "float":
			handler.CompareFloatWithTestlib(boxPath, judgePath, &maxTime, &maxRSS, &finalResult, submission.CheckerPrecision)
		case "int":
			handler.CompareWithTestlib(boxPath, judgePath, &maxTime, &maxRSS, &finalResult, "int_checker")
		case "unordered":
			handler.CompareWithTestlib(boxPath, judgePath, &maxTime, &maxRSS, &finalResult, "unordered_checker")
		default:
			if submission.CheckerStrictSpace {
				handler.CompareWithTestlib(boxPath, judgePath, &maxTime, &maxRSS, &finalResult, "strict_checker")
			} else {
				handler.CompareWithTestlib(boxPath, judgePath, &maxTime, &maxRSS, &finalResult, "default_checker")
			}
		}

		if finalResult != "ac" {
			break
		}
	}

	return structs.Verdict{
		Submission: submission,
		Result:     finalResult,
		MaxTime:    &maxTime,
		MaxRSS:     &maxRSS,
	}
}
