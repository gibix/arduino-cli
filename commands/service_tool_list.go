package commands

import (
	"context"

	"github.com/arduino/arduino-cli/commands/internal/instances"
	rpc "github.com/arduino/arduino-cli/rpc/cc/arduino/cli/commands/v1"
)

// ToolList returns a list of installed tools
func (s *arduinoCoreServerImpl) ToolList(ctx context.Context, req *rpc.ToolListRequest) (*rpc.ToolListResponse, error) {
	pme, release, err := instances.GetPackageManagerExplorer(req.GetInstance())
	if err != nil {
		return nil, err
	}
	defer release()

	installedTools := pme.GetAllInstalledToolsReleases()
	tools := make([]*rpc.InstalledTool, 0, len(installedTools))
	for _, toolRelease := range installedTools {
		installDir := ""
		if toolRelease.InstallDir != nil {
			installDir = toolRelease.InstallDir.String()
		}
		tools = append(tools, &rpc.InstalledTool{
			Packager:   toolRelease.Tool.Package.Name,
			Name:       toolRelease.Tool.Name,
			Version:    toolRelease.Version.String(),
			InstallDir: installDir,
		})
	}

	return &rpc.ToolListResponse{Tools: tools}, nil
}
