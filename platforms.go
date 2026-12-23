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
// Options / iOS-specific options. `--json` is a global flag, so it goes before the `patch` command.
func buildPatchArgs(cfg config, spec platformSpec) ([]string, error) {
	args := []string{"--json", "patch", spec.platformArg}

	if cfg.DryRun {
		args = append(args, "--dry-run")
	}
	if v := patchReleaseVersion(cfg); v != "" {
		args = append(args, "--release-version="+v)
	}
	if cfg.PatchGroup != "" {
		args = append(args, "--patch-group="+cfg.PatchGroup)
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
	if cfg.RolloutPercentage != "" {
		args = append(args, "--rollout="+cfg.RolloutPercentage)
	}
	if cfg.RolloutSteps != "" {
		args = append(args, "--rollout-steps="+cfg.RolloutSteps)
		if cfg.RolloutPauseWeekends {
			args = append(args, "--pause-weekends")
		}
		if cfg.RolloutTimezone != "" {
			args = append(args, "--timezone="+cfg.RolloutTimezone)
		}
	}
	if cfg.PatchKey != "" {
		args = append(args, "--patch-key="+cfg.PatchKey)
	}
	if cfg.AllowAssetDiffs {
		args = append(args, "--allow-asset-diffs")
	}
	if cfg.AllowNativeDiffs {
		args = append(args, "--allow-native-diffs")
	}
	if cfg.AllowBuildFlagDiffs {
		args = append(args, "--allow-build-flag-diffs")
	}
	for _, kv := range cfg.DartDefines {
		args = append(args, "--dart-define="+kv)
	}
	for _, f := range cfg.DartDefineFiles {
		args = append(args, "--dart-define-from-file="+f)
	}
	if cfg.SplitDebugInfo != "" {
		args = append(args, "--split-debug-info="+cfg.SplitDebugInfo)
	}
	if cfg.PublicKeyPath != "" {
		args = append(args, "--public-key-path="+cfg.PublicKeyPath)
	}
	if cfg.PrivateKeyPath != "" {
		args = append(args, "--private-key-path="+cfg.PrivateKeyPath)
	}
	if cfg.NativeCache {
		args = append(args, "--native-cache")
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
		if cfg.IOSShareDebugInfo {
			args = append(args, "--share-debug-info")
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

// patchReleaseVersion returns the --release-version to pass, or "" for none. With a patch group,
// --release-version names a single member of the group, so `latest` (which isn't a release in any group)
// is dropped to patch every active release in the group instead.
func patchReleaseVersion(cfg config) string {
	if cfg.PatchGroup != "" && cfg.ReleaseVersion == "latest" {
		return ""
	}
	return cfg.ReleaseVersion
}
