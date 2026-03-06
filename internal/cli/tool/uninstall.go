package tool

import (
	"context"
	"fmt"
	"os"

	"github.com/arduino/arduino-cli/commands"
	"github.com/arduino/arduino-cli/internal/cli/arguments"
	"github.com/arduino/arduino-cli/internal/cli/feedback"
	"github.com/arduino/arduino-cli/internal/cli/instance"
	"github.com/arduino/arduino-cli/internal/i18n"
	rpc "github.com/arduino/arduino-cli/rpc/cc/arduino/cli/commands/v1"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

func initUninstallCommand(srv rpc.ArduinoCoreServiceServer) *cobra.Command {
	var scriptFlags arguments.PrePostScriptsFlags
	uninstallCommand := &cobra.Command{
		Use:   fmt.Sprintf("uninstall %s:%s@%s...", i18n.Tr("PACKAGER"), i18n.Tr("TOOL"), i18n.Tr("VERSION")),
		Short: i18n.Tr("Uninstalls one or more tools."),
		Long:  i18n.Tr("Uninstalls one or more tools."),
		Example: "  " + os.Args[0] + " tool uninstall arduino:avr-gcc@7.3.0-atmel3.6.1-arduino7",
		Args: cobra.MinimumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			runToolUninstallCommand(cmd.Context(), srv, args, scriptFlags)
		},
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			return arguments.GetInstalledTools(cmd.Context(), srv), cobra.ShellCompDirectiveDefault
		},
	}
	scriptFlags.AddToCommand(uninstallCommand)
	return uninstallCommand
}

func runToolUninstallCommand(ctx context.Context, srv rpc.ArduinoCoreServiceServer, args []string, scriptFlags arguments.PrePostScriptsFlags) {
	logrus.Info("Executing `arduino-cli tool uninstall`")
	inst := instance.CreateAndInit(ctx, srv)

	toolRefs, err := arguments.ParseToolReferences(args)
	if err != nil {
		feedback.Fatal(i18n.Tr("Invalid argument passed: %v", err), feedback.ErrBadArgument)
	}

	for _, toolRef := range toolRefs {
		toolUninstallRequest := &rpc.ToolUninstallRequest{
			Instance:         inst,
			Packager:         toolRef.PackageName,
			Name:             toolRef.Architecture,
			Version:          toolRef.Version,
			SkipPreUninstall: scriptFlags.DetectSkipPreUninstallValue(),
		}
		stream := commands.ToolUninstallStreamResponseToCallbackFunction(ctx, feedback.TaskProgress())
		if err := srv.ToolUninstall(toolUninstallRequest, stream); err != nil {
			feedback.Fatal(i18n.Tr("Error during uninstall: %v", err), feedback.ErrGeneric)
		}
	}
}
