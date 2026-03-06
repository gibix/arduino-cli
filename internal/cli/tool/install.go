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

func initInstallCommand(srv rpc.ArduinoCoreServiceServer) *cobra.Command {
	var scriptFlags arguments.PrePostScriptsFlags
	installCommand := &cobra.Command{
		Use:   fmt.Sprintf("install %s:%s[@%s]...", i18n.Tr("PACKAGER"), i18n.Tr("TOOL"), i18n.Tr("VERSION")),
		Short: i18n.Tr("Installs one or more tools."),
		Long:  i18n.Tr("Installs one or more tools."),
		Example: "  # " + i18n.Tr("download the latest version of a tool.") + "\n" +
			"  " + os.Args[0] + " tool install arduino:avr-gcc\n\n" +
			"  # " + i18n.Tr("download a specific version.") + "\n" +
			"  " + os.Args[0] + " tool install arduino:avr-gcc@7.3.0-atmel3.6.1-arduino7",
		Args: cobra.MinimumNArgs(1),
		PreRun: func(cmd *cobra.Command, args []string) {
			arguments.CheckFlagsConflicts(cmd, "run-post-install", "skip-post-install")
		},
		Run: func(cmd *cobra.Command, args []string) {
			runToolInstallCommand(cmd.Context(), srv, args, scriptFlags)
		},
	}
	scriptFlags.AddToCommand(installCommand)
	return installCommand
}

func runToolInstallCommand(ctx context.Context, srv rpc.ArduinoCoreServiceServer, args []string, scriptFlags arguments.PrePostScriptsFlags) {
	logrus.Info("Executing `arduino-cli tool install`")
	inst := instance.CreateAndInit(ctx, srv)

	toolRefs, err := arguments.ParseToolReferences(args)
	if err != nil {
		feedback.Fatal(i18n.Tr("Invalid argument passed: %v", err), feedback.ErrBadArgument)
	}

	for _, toolRef := range toolRefs {
		toolInstallRequest := &rpc.ToolInstallRequest{
			Instance:        inst,
			Packager:        toolRef.PackageName,
			Name:            toolRef.Architecture,
			Version:         toolRef.Version,
			SkipPostInstall: scriptFlags.DetectSkipPostInstallValue(),
		}
		stream := commands.ToolInstallStreamResponseToCallbackFunction(ctx, feedback.ProgressBar(), feedback.TaskProgress())
		if err := srv.ToolInstall(toolInstallRequest, stream); err != nil {
			feedback.Fatal(i18n.Tr("Error during install: %v", err), feedback.ErrGeneric)
		}
	}
}
