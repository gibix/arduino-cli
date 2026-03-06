package tool

import (
	"context"
	"os"

	"github.com/arduino/arduino-cli/internal/cli/feedback"
	"github.com/arduino/arduino-cli/internal/cli/feedback/table"
	"github.com/arduino/arduino-cli/internal/cli/instance"
	"github.com/arduino/arduino-cli/internal/i18n"
	rpc "github.com/arduino/arduino-cli/rpc/cc/arduino/cli/commands/v1"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

func initListCommand(srv rpc.ArduinoCoreServiceServer) *cobra.Command {
	listCommand := &cobra.Command{
		Use:     "list",
		Short:   i18n.Tr("Shows the list of installed tools."),
		Long:    i18n.Tr("Shows the list of installed tools."),
		Example: "  " + os.Args[0] + " tool list",
		Args:    cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			runToolListCommand(cmd.Context(), srv)
		},
	}
	return listCommand
}

func runToolListCommand(ctx context.Context, srv rpc.ArduinoCoreServiceServer) {
	logrus.Info("Executing `arduino-cli tool list`")
	inst := instance.CreateAndInit(ctx, srv)

	resp, err := srv.ToolList(ctx, &rpc.ToolListRequest{Instance: inst})
	if err != nil {
		feedback.Fatal(i18n.Tr("Error listing tools: %v", err), feedback.ErrGeneric)
	}

	feedback.PrintResult(&toolListResult{Tools: resp.GetTools()})
}

type toolListResult struct {
	Tools []*rpc.InstalledTool `json:"tools"`
}

// Data implements feedback.Result interface
func (r *toolListResult) Data() interface{} {
	return r
}

// String implements feedback.Result interface
func (r *toolListResult) String() string {
	if len(r.Tools) == 0 {
		return i18n.Tr("No tools installed.")
	}
	t := table.New()
	t.SetHeader(i18n.Tr("Packager"), i18n.Tr("Name"), i18n.Tr("Version"), i18n.Tr("Install directory"))
	for _, tool := range r.Tools {
		t.AddRow(tool.GetPackager(), tool.GetName(), tool.GetVersion(), tool.GetInstallDir())
	}
	return t.Render()
}
