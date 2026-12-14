package cli

import (
	"fmt"

	"github.com/floppa/yxa-cli/internal/config"
	"github.com/floppa/yxa-cli/internal/executor"
)

// InitializeApp sets up the basic root command structure and loads configuration.
var InitializeApp = func() (*RootCommand, error) {
	// Create a default executor
	exec := executor.NewDefaultExecutor()

	// Create the root command with nil config initially
	root := NewRootCommand(nil, exec)

	// Load configuration and register commands
	// Resolve the config before command registration so environment and flag
	// overrides take precedence over a local yxa.yml.
	path, err := config.ResolveConfigPath(ConfigFlag)
	if err != nil {
		return root, nil
	}
	if err := root.loadConfigAndRegisterCommands(path); err != nil {
		return root, fmt.Errorf("failed to load configuration: %w", err)
	}

	return root, nil
}
