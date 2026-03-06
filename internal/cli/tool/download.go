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

func initDownloadCommand(srv rpc.ArduinoCoreServiceServer) *cobra.Command {
	downloadCommand := &cobra.Command{
		Use:   fmt.Sprintf("download %s:%s[@%s]...", i18n.Tr("PACKAGER"), i18n.Tr("TOOL"), i18n.Tr("VERSION")),
		Short: i18n.Tr("Downloads one or more tools without installing."),
		Long:  i18n.Tr("Downloads one or more tools without installing."),
		Example: "  # " + i18n.Tr("download the latest version of a tool.") + "\n" +
			"  " + os.Args[0] + " tool download arduino:avr-gcc\n\n" +
			"  # " + i18n.Tr("download a specific version.") + "\n" +
			"  " + os.Args[0] + " tool download arduino:avr-gcc@7.3.0-atmel3.6.1-arduino7",
		Args: cobra.MinimumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			runToolDownloadCommand(cmd.Context(), srv, args)
		},
	}
	return downloadCommand
}

func runToolDownloadCommand(ctx context.Context, srv rpc.ArduinoCoreServiceServer, args []string) {
	logrus.Info("Executing `arduino-cli tool download`")
	inst := instance.CreateAndInit(ctx, srv)

	toolRefs, err := arguments.ParseToolReferences(args)
	if err != nil {
		feedback.Fatal(i18n.Tr("Invalid argument passed: %v", err), feedback.ErrBadArgument)
	}

	for _, toolRef := range toolRefs {
		toolDownloadRequest := &rpc.ToolDownloadRequest{
			Instance: inst,
			Packager: toolRef.PackageName,
			Name:     toolRef.Architecture,
			Version:  toolRef.Version,
		}
		stream := commands.ToolDownloadStreamResponseToCallbackFunction(ctx, feedback.ProgressBar())
		if err := srv.ToolDownload(toolDownloadRequest, stream); err != nil {
			feedback.Fatal(i18n.Tr("Error during download: %v", err), feedback.ErrGeneric)
		}
	}
}
