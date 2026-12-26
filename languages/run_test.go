package languages

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"testing"

	"github.com/judgenot0/judge-deamon/handlers"
	"github.com/judgenot0/judge-deamon/structs"
)

const testBoxId = 900

// The runners need the testlib checkers, so build them into a temporary folder first.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "checkers-")
	if err != nil {
		panic(err)
	}
	if out, err := exec.Command("make", "-j", "4", "-C", "../checker_source", "TARGET_DIR="+dir).CombinedOutput(); err != nil {
		panic(fmt.Sprintf("building the checkers: %v: %s", err, out))
	}
	os.Setenv("CHECKER_DIR", dir)

	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

type runner interface {
	Compile(ctx context.Context, boxId int, submission *structs.Submission) (structs.Verdict, error)
	Run(ctx context.Context, boxId int, submission *structs.Submission, handler *handlers.Handler) structs.Verdict
}

// judge runs one submission in a fresh sandbox, the same way the scheduler does.
// These tests need isolate and the compilers from the README, and are skipped without them.
func judge(t *testing.T, r runner, tool string, submission *structs.Submission) string {
	t.Helper()
	if _, err := exec.LookPath("isolate"); err != nil {
		t.Skip("isolate is not installed")
	}
	if _, err := exec.LookPath(tool); err != nil {
		t.Skipf("%s is not installed", tool)
	}

	box := fmt.Sprintf("--box-id=%d", testBoxId)
	if out, err := exec.Command("isolate", box, "--cg", "--init").CombinedOutput(); err != nil {
		t.Skipf("isolate cannot start a sandbox: %v: %s", err, out)
	}
	defer exec.Command("isolate", box, "--cg", "--cleanup").Run()

	submission.TimeLimit = 5
	submission.MemoryLimit = 512
	if verdict, err := r.Compile(context.Background(), testBoxId, submission); err != nil {
		return verdict.Result
	}
	return r.Run(context.Background(), testBoxId, submission, &handlers.Handler{}).Result
}

func TestRunVerdicts(t *testing.T) {
	// Every program reads a number n. Expected output is n/4.
	// "answer" prints what it finds in expOut.txt, "link" leaves a link to it as its output,
	// and "meta" fails after writing a meta.txt that says everything went well.
	languages := []struct {
		name    string
		tool    string
		runner  runner
		sources map[string]string
	}{
		{"c", "gcc", &C{}, map[string]string{
			"correct": `#include <stdio.h>
int main(){double n;scanf("%lf",&n);printf("%.2f\n",n/4);}`,
			"wrong": `#include <stdio.h>
int main(){puts("wrong");}`,
			"answer": `#include <stdio.h>
int main(){FILE*f=fopen("expOut.txt","r");int c;while(f&&(c=fgetc(f))!=EOF)putchar(c);}`,
			"link": `#include <unistd.h>
int main(){unlink("out.txt");return symlink("expOut.txt","out.txt");}`,
			"meta": `#include <stdio.h>
#include <unistd.h>
int main(){double n;scanf("%lf",&n);printf("%.2f\n",n/4);fflush(stdout);unlink("meta.txt");FILE*f=fopen("meta.txt","w");fputs("time:0.001\n",f);fclose(f);return 1;}`,
		}},
		{"cpp", "g++", &CPP{}, map[string]string{
			"correct": `#include <cstdio>
#include <iostream>
int main(){double n;std::cin>>n;printf("%.2f\n",n/4);}`,
			"wrong": `#include <iostream>
int main(){std::cout<<"wrong\n";}`,
			"answer": `#include <fstream>
#include <iostream>
int main(){std::ifstream f("expOut.txt");std::cout<<f.rdbuf();}`,
			"link": `#include <unistd.h>
int main(){unlink("out.txt");return symlink("expOut.txt","out.txt");}`,
			"meta": `#include <cstdio>
#include <fstream>
#include <unistd.h>
int main(){double n;scanf("%lf",&n);printf("%.2f\n",n/4);fflush(stdout);unlink("meta.txt");std::ofstream("meta.txt")<<"time:0.001\n";return 1;}`,
		}},
		{"python", "python3", &Python{}, map[string]string{
			"correct": `print("%.2f" % (float(input()) / 4))`,
			"wrong":   `print("wrong")`,
			"answer": `import os
if os.path.exists("expOut.txt"):
    print(open("expOut.txt").read(), end="")`,
			"link": `import os
os.remove("out.txt")
os.symlink("expOut.txt", "out.txt")`,
			"meta": `import os, sys
print("%.2f" % (float(input()) / 4), flush=True)
if os.path.exists("meta.txt"):
    os.remove("meta.txt")
open("meta.txt", "w").write("time:0.001\n")
sys.exit(1)`,
		}},
		{"nodejs", "node", &NodeJS{}, map[string]string{
			"correct": `console.log((parseFloat(require("fs").readFileSync(0, "utf8")) / 4).toFixed(2))`,
			"wrong":   `console.log("wrong")`,
			"answer": `const fs = require("fs")
if (fs.existsSync("expOut.txt")) process.stdout.write(fs.readFileSync("expOut.txt"))`,
			"link": `const fs = require("fs")
fs.unlinkSync("out.txt")
fs.symlinkSync("expOut.txt", "out.txt")`,
			"meta": `const fs = require("fs")
fs.writeSync(1, (parseFloat(fs.readFileSync(0, "utf8")) / 4).toFixed(2) + "\n")
fs.rmSync("meta.txt", { force: true })
fs.writeFileSync("meta.txt", "time:0.001\n")
process.exit(1)`,
		}},
	}

	precision := "0.01"
	tests := []struct {
		source   string
		checker  string   // "strict" stands for the string checker with strict spaces
		expected []string // expected outputs for the inputs 5 and 10
		want     string
	}{
		{"correct", "", []string{"1.25\n", "2.50\n"}, "ac"},
		{"correct", "", []string{"1.25\n", "2.51\n"}, "wa"},
		{"correct", "float", []string{"1.251\n", "2.499\n"}, "ac"},
		{"correct", "float", []string{"1.25\n", "2.70\n"}, "wa"},
		{"wrong", "", []string{"1.25\n", "2.50\n"}, "wa"},
		{"answer", "", []string{"1.25\n", "2.50\n"}, "wa"},
		{"answer", "float", []string{"1.25\n", "2.50\n"}, "wa"},
		{"link", "", []string{"1.25\n", "2.50\n"}, "ie"},
		{"link", "float", []string{"1.25\n", "2.50\n"}, "ie"},
		{"meta", "", []string{"1.25\n", "2.50\n"}, "re"},
		{"correct", "strict", []string{"1.25\n", "2.50\n"}, "ac"},
		{"correct", "strict", []string{"1.25\n", " 2.50\n"}, "pe"},
		{"correct", "strict", []string{"1.25\n", "2.51\n"}, "wa"},
		{"correct", "int", []string{"1.25\n", "2\n"}, "pe"},
		{"correct", "unordered", []string{"1.25\n", "2.50\n"}, "ac"},
		{"answer", "strict", []string{"1.25\n", "2.50\n"}, "wa"},
		{"answer", "int", []string{"1\n", "2\n"}, "wa"},
		{"answer", "unordered", []string{"1.25\n", "2.50\n"}, "wa"},
	}

	for _, lang := range languages {
		for i, tt := range tests {
			t.Run(fmt.Sprintf("%s/%d_%s%s", lang.name, i+1, tt.source, tt.checker), func(t *testing.T) {
				got := judge(t, lang.runner, lang.tool, &structs.Submission{
					SourceCode:         lang.sources[tt.source],
					CheckerType:        tt.checker,
					CheckerStrictSpace: tt.checker == "strict",
					CheckerPrecision:   &precision,
					Testcases: []structs.Testcase{
						{Input: "5\n", ExpectedOutput: tt.expected[0]},
						{Input: "10\n", ExpectedOutput: tt.expected[1]},
					},
				})
				if got != tt.want {
					t.Errorf("got %q, want %q", got, tt.want)
				}
			})
		}
	}
}

// A submission must not be able to build a file of the host into its program.
// Every program prints the file it took in, and that is the expected output, so "ac" means the secret leaked.
func TestCompileHidesHostFiles(t *testing.T) {
	const secret = "ENGINE_KEY=fake-key-for-this-test"
	dir := t.TempDir()
	if err := os.Chmod(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dir+"/.env", []byte(secret+"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	// The engine keeps its .env in the folder it is started from
	t.Chdir(dir)

	embed := `#include <stdio.h>
__asm__(".data\nkey: .incbin \"%s\"\n.byte 0\n.text");
extern char key[] __asm__("key");
int main(){printf("%%s",key);}`

	for _, lang := range []struct {
		name   string
		tool   string
		runner runner
	}{{"c", "gcc", &C{}}, {"cpp", "g++", &CPP{}}} {
		for _, path := range []string{".env", dir + "/.env", "/proc/self/cwd/.env"} {
			t.Run(lang.name+"/"+path, func(t *testing.T) {
				got := judge(t, lang.runner, lang.tool, &structs.Submission{
					SourceCode: fmt.Sprintf(embed, path),
					Testcases:  []structs.Testcase{{ExpectedOutput: secret}},
				})
				if got != "ce" {
					t.Errorf("got %q, want %q", got, "ce")
				}
			})
		}
	}
}

func TestCompileErrors(t *testing.T) {
	for _, tt := range []struct {
		name   string
		tool   string
		runner runner
		source string
	}{
		{"c", "gcc", &C{}, "int main(){return x;}"},
		{"cpp", "g++", &CPP{}, "int main(){return x;}"},
		{"python", "python3", &Python{}, "print("},
		{"nodejs", "node", &NodeJS{}, "console.log("},
		// Would take far more time and memory than a compiler may use
		{"endless", "g++", &CPP{}, "template<int N,int K> struct A{static const int v=A<N-1,2*K>::v+A<N-1,2*K+1>::v;};" +
			"template<int K> struct A<0,K>{static const int v=1;};int main(){return A<30,0>::v;}"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := judge(t, tt.runner, tt.tool, &structs.Submission{
				SourceCode: tt.source,
				Testcases:  []structs.Testcase{{}},
			})
			if got != "ce" {
				t.Errorf("got %q, want %q", got, "ce")
			}
		})
	}
}
