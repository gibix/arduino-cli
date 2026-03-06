package tool

import (
	"os"

	"github.com/arduino/arduino-cli/internal/i18n"
	rpc "github.com/arduino/arduino-cli/rpc/cc/arduino/cli/commands/v1"
	"github.com/spf13/cobra"
)

// NewCommand created a new `tool` command
func NewCommand(srv rpc.ArduinoCoreServiceServer) *cobra.Command {
	toolCommand := &cobra.Command{
		Use:     "tool",
		Short:   i18n.Tr("Arduino tool operations."),
		Long:    i18n.Tr("Arduino tool operations."),
		Example: "  " + os.Args[0] + " tool install arduino:avr-gcc",
	}

	toolCommand.AddCommand(initInstallCommand(srv))
	toolCommand.AddCommand(initDownloadCommand(srv))
	toolCommand.AddCommand(initUninstallCommand(srv))
	toolCommand.AddCommand(initListCommand(srv))

	return toolCommand
}
