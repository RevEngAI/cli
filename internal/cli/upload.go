package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/RevEngAI/cli/internal/config"
	sdk "github.com/RevEngAI/sdk-go/v4"
	"github.com/spf13/cobra"
)

const uploadFileTypeBinary = "BINARY"

type analysisOptions struct {
	visibility *choice
	platform   *choice
	isa        *choice
	fileFormat *choice
}

func (o analysisOptions) createRequest(filename, sha256Hash string) sdk.CreateRequest {
	request := sdk.NewCreateRequest(filename, sha256Hash)
	request.AnalysisScope = o.visibility.apiValue()
	binaryConfig := sdk.BinaryConfig{
		Platform:   o.platform.apiValue(),
		Isa:        o.isa.apiValue(),
		FileFormat: o.fileFormat.apiValue(),
	}
	if binaryConfig.Platform != nil || binaryConfig.Isa != nil || binaryConfig.FileFormat != nil {
		request.BinaryConfig = &binaryConfig
	}
	return *request
}

func newUploadCommand(configPath *string) *cobra.Command {
	options := analysisOptions{
		visibility: newChoice(
			"public",
			choiceOption{name: "public", apiValue: string(sdk.ANALYSISSCOPE_PUBLIC)},
			choiceOption{name: "private", apiValue: string(sdk.ANALYSISSCOPE_PRIVATE)},
		),
		platform: newChoice(
			choiceAuto,
			choiceOption{name: choiceAuto},
			choiceOption{name: "windows", apiValue: string(sdk.PLATFORM_WINDOWS)},
			choiceOption{name: "linux", apiValue: string(sdk.PLATFORM_LINUX)},
			choiceOption{name: "android", apiValue: string(sdk.PLATFORM_ANDROID)},
		),
		isa: newChoice(
			choiceAuto,
			choiceOption{name: choiceAuto},
			choiceOption{name: "x86", apiValue: string(sdk.ISA_X86)},
			choiceOption{name: "x86_64", apiValue: string(sdk.ISA_X86_64)},
			choiceOption{name: "arm64", apiValue: string(sdk.ISA_ARM)},
		),
		fileFormat: newChoice(
			choiceAuto,
			choiceOption{name: choiceAuto},
			choiceOption{name: "pe", apiValue: string(sdk.FILEFORMAT_PE)},
			choiceOption{name: "elf", apiValue: string(sdk.FILEFORMAT_ELF)},
			choiceOption{name: "blob", apiValue: string(sdk.FILEFORMAT_BLOB)},
		),
	}
	command := &cobra.Command{
		Use:   "upload <file>...",
		Short: "Upload binaries and start their analyses",
		Long:  "Upload binaries and start an analysis of each.\nPrints \"<sha256>  <path>  <analysis URL>\" per file.",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, paths []string) error {
			settings, err := config.Load(*configPath)
			if err != nil {
				return err
			}
			ctx, client := newClient(cmd.Context(), settings)

			var failures []error
			for _, path := range paths {
				line, err := uploadBinary(ctx, client, settings, path, options)
				if err != nil {
					failures = append(failures, err)
				}
				if line == "" {
					continue
				}
				if _, err := fmt.Fprintln(cmd.OutOrStdout(), line); err != nil {
					return errors.Join(append(failures, fmt.Errorf("writing output: %w", err))...)
				}
			}
			return errors.Join(failures...)
		},
	}
	command.Flags().Var(options.visibility, "visibility", options.visibility.usage("analysis visibility"))
	command.Flags().Var(options.platform, "platform", options.platform.usage("target platform"))
	command.Flags().Var(options.isa, "isa", options.isa.usage("instruction set architecture"))
	command.Flags().Var(options.fileFormat, "file-format", options.fileFormat.usage("file format"))
	return command
}

// uploadBinary returns the output line for path, which is non-empty whenever the upload succeeded.
func uploadBinary(
	ctx context.Context,
	client *sdk.APIClient,
	settings *config.Settings,
	path string,
	options analysisOptions,
) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	// The SDK closes file after reading it.
	upload, _, err := client.BinariesAPI.V3UploadFile(ctx).File(file).UploadFileType(uploadFileTypeBinary).Execute()
	if err != nil {
		return "", fmt.Errorf("uploading %s: %w", path, describeAPIError(err))
	}
	uploaded := upload.Sha256Hash + "  " + path
	if len(upload.AnalysisRequirements) > 0 {
		reasons := make([]string, 0, len(upload.AnalysisRequirements))
		for _, requirement := range upload.AnalysisRequirements {
			reasons = append(reasons, requirement.Reason)
		}
		return uploaded, fmt.Errorf(
			"%s was uploaded but cannot be analysed as-is: %s",
			path,
			strings.Join(reasons, "; "),
		)
	}

	operation, _, err := client.AnalysesCoreAPI.V3CreateAnalysis(ctx).
		CreateRequest(options.createRequest(filepath.Base(path), upload.Sha256Hash)).
		XRevEngApplication(userAgent()).
		Execute()
	if err != nil {
		return uploaded, fmt.Errorf("starting analysis of %s: %w", path, describeAPIError(err))
	}
	analysisID, err := createdAnalysisID(operation)
	if err != nil {
		return uploaded, fmt.Errorf("starting analysis of %s: %w", path, err)
	}
	return fmt.Sprintf("%s  %s/analyses/%d", uploaded, settings.PortalHostname, analysisID), nil
}

// createdAnalysisID reads the ID from the operation's metadata while pending, or its response once done.
func createdAnalysisID(operation *sdk.OperationCreateMetadataCreateResult) (int64, error) {
	if operation.Error != nil {
		return 0, fmt.Errorf("operation %s failed: %s", operation.Name, operation.Error.Message)
	}
	if operation.Metadata != nil {
		return operation.Metadata.AnalysisId, nil
	}
	if operation.Response != nil {
		return operation.Response.AnalysisId, nil
	}
	return 0, fmt.Errorf("operation %s carried no analysis ID", operation.Name)
}
