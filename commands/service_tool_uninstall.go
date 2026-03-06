package commands

import (
	"context"

	"github.com/arduino/arduino-cli/commands/internal/instances"
	"github.com/arduino/arduino-cli/internal/i18n"
	rpc "github.com/arduino/arduino-cli/rpc/cc/arduino/cli/commands/v1"
)

// ToolUninstallStreamResponseToCallbackFunction returns a gRPC stream to be used in ToolUninstall that sends
// all responses to the callback function.
func ToolUninstallStreamResponseToCallbackFunction(ctx context.Context, taskCB rpc.TaskProgressCB) rpc.ArduinoCoreService_ToolUninstallServer {
	return streamResponseToCallback(ctx, func(r *rpc.ToolUninstallResponse) error {
		if r.GetTaskProgress() != nil {
			taskCB(r.GetTaskProgress())
		}
		return nil
	})
}

// ToolUninstall uninstalls a tool
func (s *arduinoCoreServerImpl) ToolUninstall(req *rpc.ToolUninstallRequest, stream rpc.ArduinoCoreService_ToolUninstallServer) error {
	syncSend := NewSynchronizedSend(stream.Send)
	ctx := stream.Context()
	taskCB := func(p *rpc.TaskProgress) {
		syncSend.Send(&rpc.ToolUninstallResponse{
			Message: &rpc.ToolUninstallResponse_TaskProgress{
				TaskProgress: p,
			},
		})
	}

	pme, release, err := instances.GetPackageManagerExplorer(req.GetInstance())
	if err != nil {
		return err
	}
	defer release()

	toolRelease, err := findToolRelease(pme, req.GetPackager(), req.GetName(), req.GetVersion())
	if err != nil {
		return err
	}

	if pme.IsToolRequired(toolRelease) {
		taskCB(&rpc.TaskProgress{Message: i18n.Tr("WARNING: tool %s is required by an installed platform", toolRelease)})
	}

	if err := pme.UninstallTool(toolRelease, taskCB, req.GetSkipPreUninstall()); err != nil {
		return err
	}

	if err := s.Init(&rpc.InitRequest{Instance: req.GetInstance()}, InitStreamResponseToCallbackFunction(ctx, nil)); err != nil {
		return err
	}

	return syncSend.Send(&rpc.ToolUninstallResponse{
		Message: &rpc.ToolUninstallResponse_Result_{
			Result: &rpc.ToolUninstallResponse_Result{},
		},
	})
}
