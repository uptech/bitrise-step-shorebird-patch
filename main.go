package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bitrise-io/go-steputils/stepconf"
	"github.com/bitrise-io/go-steputils/tools"
	"github.com/bitrise-io/go-utils/log"
	"github.com/bitrise-io/go-utils/pathutil"
)

type config struct {
	ProjectLocation string          `env:"project_location,dir"`
	ShorebirdToken  stepconf.Secret `env:"shorebird_token"`
	IsDebugMode     bool            `env:"is_debug_mode,opt[true,false]"`

	Platform             string   `env:"platform,opt[both,ios,android]"`
	ReleaseVersion       string   `env:"release_version"`
	PatchGroup           string   `env:"patch_group"`
	Flavor               string   `env:"flavor"`
	Target               string   `env:"target"`
	Track                string   `env:"track,required"`
	RolloutPercentage    string   `env:"rollout_percentage"`
	RolloutSteps         string   `env:"rollout_steps"`
	RolloutPauseWeekends bool     `env:"rollout_pause_weekends,opt[true,false]"`
	RolloutTimezone      string   `env:"rollout_timezone"`
	PatchKey             string   `env:"patch_key"`
	DryRun               bool     `env:"dry_run,opt[true,false]"`
	AllowAssetDiffs      bool     `env:"allow_asset_diffs,opt[true,false]"`
	AllowNativeDiffs     bool     `env:"allow_native_diffs,opt[true,false]"`
	AllowBuildFlagDiffs  bool     `env:"allow_build_flag_diffs,opt[true,false]"`
	DartDefines          []string `env:"dart_define_list,multiline"`
	DartDefineFiles      []string `env:"dart_define_file_list,multiline"`
	SplitDebugInfo       string   `env:"split_debug_info"`
	PublicKeyPath        string   `env:"public_key_path"`
	PrivateKeyPath       string   `env:"private_key_path"`
	NativeCache          bool     `env:"native_cache,opt[true,false]"`
	AdditionalParams     string   `env:"additional_params"`

	IOSCodesign           bool   `env:"ios_codesign,opt[true,false]"`
	IOSCodesignIdentity   string `env:"ios_codesign_identity"`
	IOSExportMethod       string `env:"ios_export_method"`
	IOSExportOptionsPlist string `env:"ios_export_options_plist"`
	IOSMinLinkPercentage  string `env:"ios_min_link_percentage"`
	IOSShareDebugInfo     bool   `env:"ios_share_debug_info,opt[true,false]"`
	IOSAdditionalParams   string `env:"ios_additional_params"`

	AndroidAdditionalParams string `env:"android_additional_params"`
}

const shorebirdAPIKeyPrefix = "sb_api_"

// validateConfig catches input combinations the Shorebird CLI would refuse, before spending time on a
// Flutter build.
func validateConfig(cfg config) error {
	token := string(cfg.ShorebirdToken)
	if token == "" {
		return fmt.Errorf("shorebird_token is empty. Set the 'Shorebird API token' input to a Shorebird Console API key (Account > API Keys), stored as a Bitrise Secret")
	}
	if !strings.HasPrefix(token, shorebirdAPIKeyPrefix) {
		return fmt.Errorf("shorebird_token is not a Shorebird API key (API keys start with %s). Legacy `shorebird login:ci` tokens are no longer accepted - create an API key in the Shorebird Console (Account > API Keys) and store it as a Bitrise Secret", shorebirdAPIKeyPrefix)
	}
	if cfg.ReleaseVersion == "" && cfg.PatchGroup == "" {
		return fmt.Errorf("release_version is empty. Set it to the release to patch (e.g. 1.0.0+1, or latest), or set patch_group to patch every active release in a group")
	}
	if cfg.RolloutPercentage != "" && cfg.RolloutSteps != "" {
		return fmt.Errorf("rollout_percentage and rollout_steps can't both be set - use one or the other")
	}
	if cfg.RolloutSteps == "" && (cfg.RolloutPauseWeekends || cfg.RolloutTimezone != "") {
		return fmt.Errorf("rollout_pause_weekends and rollout_timezone only apply with rollout_steps")
	}
	return nil
}

func failf(msg string, args ...interface{}) {
	log.Errorf(msg, args...)
	os.Exit(1)
}

func main() {
	var cfg config
	if err := stepconf.Parse(&cfg); err != nil {
		failf("Process config: failed to parse input: %s", err)
	}
	stepconf.Print(cfg)
	log.SetEnableDebugLog(cfg.IsDebugMode)

	projectLocationAbs, err := filepath.Abs(cfg.ProjectLocation)
	if err != nil {
		failf("Process config: failed to get absolute project path of %s: %s", cfg.ProjectLocation, err)
	}

	exist, err := pathutil.IsDirExists(projectLocationAbs)
	if err != nil {
		failf("Process config: failed to check if project path exists: %s", err)
	} else if !exist {
		failf("Process config: project path does not exist")
	}

	if err := validateConfig(cfg); err != nil {
		failf("Process config: %s", err)
	}
	if err := os.Setenv("SHOREBIRD_TOKEN", string(cfg.ShorebirdToken)); err != nil {
		failf("Process config: failed to set SHOREBIRD_TOKEN env var: %s", err)
	}
	if err := os.Setenv("CI", "true"); err != nil {
		failf("Process config: failed to set CI env var: %s", err)
	}

	fmt.Println()
	log.Infof("Ensuring Shorebird CLI is installed")
	shorebirdBin, err := ensureShorebirdCLI()
	if err != nil {
		failf("Run: failed to install/locate Shorebird CLI: %s", err)
	}

	if rev, err := shorebirdRevision(shorebirdBin); err != nil {
		log.Warnf("Failed to determine shorebird CLI revision: %s", err)
	} else if err := tools.ExportEnvironmentWithEnvman("SHOREBIRD_CLI_REVISION", rev); err != nil {
		log.Warnf("Failed to export SHOREBIRD_CLI_REVISION: %s", err)
	} else {
		log.Donef("- SHOREBIRD_CLI_REVISION: %s", rev)
	}

	if err := verifyShorebirdProject(projectLocationAbs); err != nil {
		failf("Process config: %s", err)
	}

	if cfg.Platform == "ios" || cfg.Platform == "both" {
		if err := prepareIOSCodesign(cfg); err != nil {
			failf("Run: %s", err)
		}
	}

	var releaseVersion, patchNumber string
	for _, spec := range platformSpecs(cfg) {
		if !spec.buildable(cfg.Platform) {
			continue
		}

		args, err := buildPatchArgs(cfg, spec)
		if err != nil {
			failf("Process config: failed to build shorebird arguments for %s: %s", spec.displayName, err)
		}

		fmt.Println()
		log.Infof("Shorebird patch: %s", spec.displayName)
		stdout, stderr, err := runShorebirdCommand(shorebirdBin, projectLocationAbs, args)
		if err != nil {
			failf("Run: shorebird patch failed for %s: %s", spec.displayName, err)
		}

		res, err := parsePatchEnvelope(stdout)
		if err != nil {
			log.Warnf("Failed to read the Shorebird CLI's JSON output, falling back to parsing its logs: %s", err)
			res.releaseVersion, res.patchNumber = parseShorebirdOutput(stderr)
		}
		if res.releaseVersion != "" {
			releaseVersion = res.releaseVersion
		}
		if res.patchNumber != "" {
			patchNumber = res.patchNumber
		}
	}

	if releaseVersion != "" {
		if err := tools.ExportEnvironmentWithEnvman("SHOREBIRD_RELEASE_VERSION", releaseVersion); err != nil {
			log.Warnf("Failed to export SHOREBIRD_RELEASE_VERSION: %s", err)
		} else {
			log.Donef("- SHOREBIRD_RELEASE_VERSION: %s", releaseVersion)
		}
	} else {
		log.Debugf("Could not parse a release version from the Shorebird CLI's output")
	}
	if patchNumber != "" {
		if err := tools.ExportEnvironmentWithEnvman("SHOREBIRD_PATCH_NUMBER", patchNumber); err != nil {
			log.Warnf("Failed to export SHOREBIRD_PATCH_NUMBER: %s", err)
		} else {
			log.Donef("- SHOREBIRD_PATCH_NUMBER: %s", patchNumber)
		}
	} else {
		log.Debugf("Could not parse a patch number from the Shorebird CLI's output")
	}

	fmt.Println()
	log.Infof("Patch complete - no build artifact was produced or exported.")
	log.Warnf("Do NOT follow this Step with a store-deployment Step (App Store Connect, Google Play, Firebase App Distribution, etc.) - there is nothing for it to consume.")
}
