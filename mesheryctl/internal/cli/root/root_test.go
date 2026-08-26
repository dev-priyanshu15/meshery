package root

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/meshery/meshery/mesheryctl/pkg/utils"
	"github.com/spf13/viper"
)

type RootCmdTestInput struct {
	Name             string
	Args             []string
	ExpectedResponse string
}

func resetFlags() {
	cfgFile = utils.DefaultConfigPath
	verbose = false
}

// TestVersionCmdRejectsPositionalArgs pins `mesheryctl version` to cobra.NoArgs.
// The command takes no operands, so a stray argument is a typo the user should
// hear about rather than have silently ignored. Args is called directly instead
// of executing the command so the check stays a unit test: RootCmd.Execute()
// would run PreRunE, which loads the meshconfig and reaches the server.
func TestVersionCmdRejectsPositionalArgs(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{name: "no arguments", args: []string{}, wantErr: false},
		{name: "one argument", args: []string{"randomArg"}, wantErr: true},
		{name: "several arguments", args: []string{"randomArg", "anotherArg"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := versionCmd.Args(versionCmd, tt.args)
			if tt.wantErr && err == nil {
				t.Errorf("versionCmd.Args(%q) = nil, want an error", tt.args)
			}
			if !tt.wantErr && err != nil {
				t.Errorf("versionCmd.Args(%q) = %v, want nil", tt.args, err)
			}
		})
	}
}

func TestRootCmdIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	// get current directory
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("Not able to get current working directory")
	}
	currDir := filepath.Dir(filename)

	// update all locations
	fixturesDirPath := filepath.Join(currDir, "fixtures")
	utils.MesheryFolder = filepath.Join(fixturesDirPath, ".meshery")
	utils.DefaultConfigPath = filepath.Join(utils.MesheryFolder, "config.yaml")
	testConfigPath := filepath.Join(fixturesDirPath, "testConfig.yaml")

	tests := []RootCmdTestInput{
		{
			Name: "Gets version",
			Args: []string{"version"},
		},
		{
			Name:             "view the channel to test if meshconfig is correctly created & loaded",
			Args:             []string{"system", "channel", "view"},
			ExpectedResponse: "Context: local\nChannel: stable\nVersion: latest\n\n",
		},
		{
			Name:             "view the channel with other config",
			Args:             []string{"system", "channel", "view", "--config", testConfigPath},
			ExpectedResponse: "Context: local2\nChannel: edge\nVersion: latest\n\n",
		},
		{
			Name:             "view the channel with verbose flag",
			Args:             []string{"system", "channel", "view", "--verbose"},
			ExpectedResponse: "Context: local\nChannel: stable\nVersion: latest\n\n",
		},
		{
			Name:             "view the channel with short verbose flag and different config",
			Args:             []string{"system", "channel", "view", "-v", "--config", testConfigPath},
			ExpectedResponse: "Context: local2\nChannel: edge\nVersion: latest\n\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			// So that flag values from any previous test are not used.
			resetFlags()
			viper.Reset()

			b := utils.SetupMeshkitLoggerTesting(t, false)
			RootCmd.SetOut(b)
			RootCmd.SetArgs(tt.Args)

			err := RootCmd.Execute()
			if err != nil {
				t.Error(err)
			}

			if tt.ExpectedResponse == "" {
				return
			}

			actualResponse := b.String()
			expectedResponse := tt.ExpectedResponse

			utils.Equals(t, expectedResponse, actualResponse)
		})
	}

	if err := os.RemoveAll(utils.MesheryFolder); err != nil {
		t.Fatal("Couldn't remove files generated while testing")
	}
}
