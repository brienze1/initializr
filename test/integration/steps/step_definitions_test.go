package steps

import (
	"context"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cucumber/godog"

	"github.com/brienze1/initializr/test/integration/mock"
)

var tags string

var binaryPath string

var binaryErr error

func init() {
	flag.StringVar(&tags, "scenarios", "", "tags to run")
}

type testUtils struct {
	repo       string
	filesystem *mock.Filesystem
	api        *mock.ApiMock
	env        map[string]string
	result     *commandResult
	mcp        *mcpSession
	saved      map[string]string
	response   string
	comparison []string
}

type commandResult struct {
	exitCode int
	stdout   string
	stderr   string
}

func TestFeatures(t *testing.T) {
	flag.Parse()
	repo, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	filesystem := mock.NewFilesystem()
	defer filesystem.Cleanup()
	api := mock.NewApiServer()
	defer api.Close()
	if os.Getenv("GOMODCACHE") == "" {
		out, err := exec.Command("go", "env", "GOMODCACHE").Output()
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Setenv("GOMODCACHE", strings.TrimSpace(string(out))); err != nil {
			t.Fatal(err)
		}
	}
	var binaryDirectory string
	binaryDirectory, binaryErr = os.MkdirTemp("", "initializr-bdd-bin-")
	if binaryErr == nil {
		defer os.RemoveAll(binaryDirectory)
		output := filepath.Join(binaryDirectory, "initializr")
		args := []string{"build", "-o", output}
		if coverPkgs := os.Getenv("INITIALIZR_COVER_PKGS"); coverPkgs != "" {
			args = append(args, "-cover", "-coverpkg="+coverPkgs)
		}
		cmd := exec.Command("go", append(args, "./cmd/initializr")...)
		cmd.Dir = repo
		if out, err := cmd.CombinedOutput(); err != nil {
			binaryErr = &buildError{output: string(out), err: err}
		} else {
			binaryPath = output
		}
	}

	suite := godog.TestSuite{
		ScenarioInitializer: func(s *godog.ScenarioContext) {
			InitializeScenario(s, repo, filesystem, api)
		},
		Options: &godog.Options{
			Format:   "pretty",
			Paths:    []string{"../features"},
			Tags:     tags,
			Strict:   true,
			TestingT: t,
		},
	}

	if suite.Run() != 0 {
		t.Fatal("non-zero status returned, failed to run feature tests")
	}
}

type buildError struct {
	output string
	err    error
}

func (b *buildError) Error() string {
	return "initializr binary could not be built: " + b.err.Error() + "\n" + b.output
}

func InitializeScenario(ctx *godog.ScenarioContext, repo string, filesystem *mock.Filesystem, api *mock.ApiMock) {
	test := &testUtils{
		repo:       repo,
		filesystem: filesystem,
		api:        api,
	}

	ctx.Before(func(ctx context.Context, sc *godog.Scenario) (context.Context, error) {
		test.env = make(map[string]string)
		test.saved = make(map[string]string)
		test.result = nil
		test.response = ""
		test.comparison = nil
		test.api.Reset()
		return ctx, test.filesystem.Reset()
	})

	ctx.After(func(ctx context.Context, sc *godog.Scenario, err error) (context.Context, error) {
		if test.mcp != nil {
			_, _ = test.mcp.stop()
			test.mcp = nil
		}
		return ctx, nil
	})

	registerGivenFilesystemSteps(ctx, test)
	registerGivenEnvSteps(ctx, test)
	registerGivenApiSteps(ctx, test)
	registerWhenCommandSteps(ctx, test)
	registerWhenMcpSteps(ctx, test)
	registerThenOutputSteps(ctx, test)
	registerThenJSONSteps(ctx, test)
	registerThenFileSteps(ctx, test)
	registerThenTermSteps(ctx, test)
	registerThenCompareSteps(ctx, test)
	registerThenApiSteps(ctx, test)
}
