package commands

import (
	"context"

	"github.com/arduino/arduino-cli/commands/internal/instances"
	rpc "github.com/arduino/arduino-cli/rpc/cc/arduino/cli/commands/v1"
)

// ToolDownloadStreamResponseToCallbackFunction returns a gRPC stream to be used in ToolDownload that sends
// all responses to the callback function.
func ToolDownloadStreamResponseToCallbackFunction(ctx context.Context, downloadCB rpc.DownloadProgressCB) rpc.ArduinoCoreService_ToolDownloadServer {
	return streamResponseToCallback(ctx, func(r *rpc.ToolDownloadResponse) error {
		if r.GetProgress() != nil {
			downloadCB(r.GetProgress())
		}
		return nil
	})
}

// ToolDownload downloads a tool to the cache
func (s *arduinoCoreServerImpl) ToolDownload(req *rpc.ToolDownloadRequest, stream rpc.ArduinoCoreService_ToolDownloadServer) error {
	ctx := stream.Context()
	syncSend := NewSynchronizedSend(stream.Send)

	pme, release, err := instances.GetPackageManagerExplorer(req.GetInstance())
	if err != nil {
		return err
	}
	defer release()

	toolRelease, err := findToolRelease(pme, req.GetPackager(), req.GetName(), req.GetVersion())
	if err != nil {
		return err
	}

	downloadCB := func(p *rpc.DownloadProgress) {
		syncSend.Send(&rpc.ToolDownloadResponse{
			Message: &rpc.ToolDownloadResponse_Progress{
				Progress: p,
			},
		})
	}

	if err := pme.DownloadToolRelease(ctx, toolRelease, downloadCB); err != nil {
		return err
	}

	return syncSend.Send(&rpc.ToolDownloadResponse{
		Message: &rpc.ToolDownloadResponse_Result_{
			Result: &rpc.ToolDownloadResponse_Result{},
		},
	})
}
