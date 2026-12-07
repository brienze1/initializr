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
	if err := pinModuleCache(); err != nil {
		t.Fatal(err)
	}
	binaryPath, binaryErr = buildBinary(repo)
	if binaryErr == nil {
		defer os.RemoveAll(filepath.Dir(binaryPath))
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

func buildBinary(repo string) (string, error) {
	directory, err := os.MkdirTemp("", "initializr-bdd-bin-")
	if err != nil {
		return "", err
	}
	output := filepath.Join(directory, "initializr")
	args := []string{"build", "-o", output}
	if coverPkgs := os.Getenv("INITIALIZR_COVER_PKGS"); coverPkgs != "" {
		args = append(args, "-cover", "-coverpkg="+coverPkgs)
	}
	args = append(args, "./cmd/initializr")
	cmd := exec.Command("go", args...)
	cmd.Dir = repo
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", &buildError{output: string(out), err: err}
	}
	return output, nil
}

func pinModuleCache() error {
	if os.Getenv("GOMODCACHE") != "" {
		return nil
	}
	out, err := exec.Command("go", "env", "GOMODCACHE").Output()
	if err != nil {
		return err
	}
	return os.Setenv("GOMODCACHE", strings.TrimSpace(string(out)))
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
		return ctx, test.before()
	})

	ctx.After(func(ctx context.Context, sc *godog.Scenario, err error) (context.Context, error) {
		test.stopLeftoverMcpServer()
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

func (t *testUtils) before() error {
	t.env = make(map[string]string)
	t.saved = make(map[string]string)
	t.result = nil
	t.response = ""
	t.comparison = nil
	t.api.Reset()
	return t.filesystem.Reset()
}
