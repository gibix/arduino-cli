package commands

import (
	"context"
	"errors"

	"github.com/arduino/arduino-cli/commands/cmderrors"
	"github.com/arduino/arduino-cli/commands/internal/instances"
	"github.com/arduino/arduino-cli/internal/arduino/cores"
	"github.com/arduino/arduino-cli/internal/arduino/cores/packagemanager"
	"github.com/arduino/arduino-cli/internal/arduino/resources"
	"github.com/arduino/arduino-cli/internal/i18n"
	rpc "github.com/arduino/arduino-cli/rpc/cc/arduino/cli/commands/v1"
	semver "go.bug.st/relaxed-semver"
)

// ToolInstallStreamResponseToCallbackFunction returns a gRPC stream to be used in ToolInstall that sends
// all responses to the callback function.
func ToolInstallStreamResponseToCallbackFunction(ctx context.Context, downloadCB rpc.DownloadProgressCB, taskCB rpc.TaskProgressCB) rpc.ArduinoCoreService_ToolInstallServer {
	return streamResponseToCallback(ctx, func(r *rpc.ToolInstallResponse) error {
		if r.GetProgress() != nil {
			downloadCB(r.GetProgress())
		}
		if r.GetTaskProgress() != nil {
			taskCB(r.GetTaskProgress())
		}
		return nil
	})
}

// ToolInstall installs a tool
func (s *arduinoCoreServerImpl) ToolInstall(req *rpc.ToolInstallRequest, stream rpc.ArduinoCoreService_ToolInstallServer) error {
	ctx := stream.Context()
	syncSend := NewSynchronizedSend(stream.Send)
	taskCB := func(p *rpc.TaskProgress) {
		syncSend.Send(&rpc.ToolInstallResponse{
			Message: &rpc.ToolInstallResponse_TaskProgress{
				TaskProgress: p,
			},
		})
	}
	downloadCB := func(p *rpc.DownloadProgress) {
		syncSend.Send(&rpc.ToolInstallResponse{
			Message: &rpc.ToolInstallResponse_Progress{
				Progress: p,
			},
		})
	}

	install := func() error {
		pme, release, err := instances.GetPackageManagerExplorer(req.GetInstance())
		if err != nil {
			return err
		}
		defer release()

		toolRelease, err := findToolRelease(pme, req.GetPackager(), req.GetName(), req.GetVersion())
		if err != nil {
			return err
		}

		if toolRelease.IsInstalled() {
			taskCB(&rpc.TaskProgress{Name: i18n.Tr("Tool %s already installed", toolRelease), Completed: true})
			return nil
		}

		if toolRelease.GetCompatibleFlavour() == nil {
			return errors.New(
				i18n.Tr("no compatible version of %[1]s tools found for the current os, try contacting %[2]s",
					toolRelease.Tool.Name, toolRelease.Tool.Package.Email))
		}

		checks := resources.IntegrityCheckFull
		if s.settings.BoardManagerEnableUnsafeInstall() {
			checks = resources.IntegrityCheckNone
		}

		// Download
		taskCB(&rpc.TaskProgress{Name: i18n.Tr("Downloading packages")})
		if err := pme.DownloadToolRelease(ctx, toolRelease, downloadCB); err != nil {
			return err
		}
		taskCB(&rpc.TaskProgress{Completed: true})

		// Install
		if err := pme.InstallTool(toolRelease, taskCB, req.GetSkipPostInstall(), checks); err != nil {
			return err
		}

		return nil
	}

	if err := install(); err != nil {
		return err
	}

	if err := s.Init(
		&rpc.InitRequest{Instance: req.GetInstance()},
		InitStreamResponseToCallbackFunction(ctx, nil),
	); err != nil {
		return err
	}

	return syncSend.Send(&rpc.ToolInstallResponse{
		Message: &rpc.ToolInstallResponse_Result_{
			Result: &rpc.ToolInstallResponse_Result{},
		},
	})
}

// findToolRelease resolves a tool release from packager, name and optional version string.
// If version is empty, the latest available version is returned.
func findToolRelease(pme *packagemanager.Explorer, packager, name, version string) (*cores.ToolRelease, error) {
	tool, err := pme.Package(packager).Tool(name).Get()
	if err != nil {
		return nil, &cmderrors.NotFoundError{
			Message: i18n.Tr("tool %[1]s not found in package %[2]s", name, packager),
			Cause:   err,
		}
	}

	if version == "" {
		toolRelease := tool.LatestRelease()
		if toolRelease == nil {
			return nil, &cmderrors.NotFoundError{
				Message: i18n.Tr("no releases available for tool %s", packager+":"+name),
			}
		}
		return toolRelease, nil
	}

	v := semver.ParseRelaxed(version)
	toolRelease := tool.FindReleaseWithRelaxedVersion(v)
	if toolRelease == nil {
		return nil, &cmderrors.NotFoundError{
			Message: i18n.Tr("required version %[1]s not found for tool %[2]s", version, packager+":"+name),
		}
	}

	return toolRelease, nil
}
