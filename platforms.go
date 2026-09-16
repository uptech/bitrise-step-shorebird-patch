package main

import (
	"fmt"
	"slices"
	"strings"

	shellquote "github.com/kballard/go-shellquote"
)

type platformSpec struct {
	displayName       string
	platformArg       string
	platformSelectors []string
	additionalParams  string
}

func (s platformSpec) buildable(platform string) bool {
	return slices.Contains(s.platformSelectors, platform)
}

func platformSpecs(cfg config) []platformSpec {
	return []platformSpec{
		{
			displayName:       "iOS",
			platformArg:       "ios",
			platformSelectors: []string{"both", "ios"},
			additionalParams:  cfg.IOSAdditionalParams,
		},
		{
			displayName:       "Android",
			platformArg:       "android",
			platformSelectors: []string{"both", "android"},
			additionalParams:  cfg.AndroidAdditionalParams,
		},
	}
}

// buildPatchArgs constructs the full argv (excluding the "shorebird" binary itself) for a single
// `shorebird patch <platform>` invocation, mirroring https://docs.shorebird.dev/code-push/patch/'s
// Options / iOS-specific options.
func buildPatchArgs(cfg config, spec platformSpec) ([]string, error) {
	args := []string{"patch", spec.platformArg}

	if cfg.DryRun {
		args = append(args, "--dry-run")
	}
	if cfg.ReleaseVersion != "" {
		args = append(args, "--release-version="+cfg.ReleaseVersion)
	}
	if cfg.Flavor != "" {
		args = append(args, "--flavor="+cfg.Flavor)
	}
	if cfg.Target != "" {
		args = append(args, "-t", cfg.Target)
	}
	if cfg.Track != "" {
		args = append(args, "--track="+cfg.Track)
	}
	if cfg.AllowAssetDiffs {
		args = append(args, "--allow-asset-diffs")
	}
	if cfg.AllowNativeDiffs {
		args = append(args, "--allow-native-diffs")
	}
	for _, kv := range cfg.DartDefines {
		args = append(args, "--dart-define="+kv)
	}
	for _, f := range cfg.DartDefineFiles {
		args = append(args, "--dart-define-from-file="+f)
	}

	if spec.platformArg == "ios" {
		if !cfg.IOSCodesign {
			args = append(args, "--no-codesign")
		}
		if cfg.IOSExportMethod != "" {
			args = append(args, "--export-method="+cfg.IOSExportMethod)
		}
		if cfg.IOSExportOptionsPlist != "" {
			args = append(args, "--export-options-plist="+cfg.IOSExportOptionsPlist)
		}
		if cfg.IOSMinLinkPercentage != "" {
			args = append(args, "--min-link-percentage="+cfg.IOSMinLinkPercentage)
		}
	}

	if strings.TrimSpace(cfg.AdditionalParams) != "" {
		extra, err := shellquote.Split(cfg.AdditionalParams)
		if err != nil {
			return nil, fmt.Errorf("parse additional_params: %w", err)
		}
		args = append(args, extra...)
	}

	if strings.TrimSpace(spec.additionalParams) != "" {
		extra, err := shellquote.Split(spec.additionalParams)
		if err != nil {
			return nil, fmt.Errorf("parse %s additional parameters: %w", spec.displayName, err)
		}
		args = append(args, "--")
		args = append(args, extra...)
	}

	return args, nil
}
