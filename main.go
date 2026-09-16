package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/bitrise-io/go-steputils/stepconf"
	"github.com/bitrise-io/go-steputils/tools"
	"github.com/bitrise-io/go-utils/log"
	"github.com/bitrise-io/go-utils/pathutil"
)

type config struct {
	ProjectLocation string          `env:"project_location,dir"`
	ShorebirdToken  stepconf.Secret `env:"shorebird_token"`
	CacheLevel      string          `env:"cache_level,opt[all,none]"`
	IsDebugMode     bool            `env:"is_debug_mode,opt[true,false]"`

	Platform         string   `env:"platform,opt[both,ios,android]"`
	ReleaseVersion   string   `env:"release_version"`
	Flavor           string   `env:"flavor"`
	Target           string   `env:"target"`
	Track            string   `env:"track,opt[stable,beta,staging]"`
	DryRun           bool     `env:"dry_run,opt[true,false]"`
	AllowAssetDiffs  bool     `env:"allow_asset_diffs,opt[true,false]"`
	AllowNativeDiffs bool     `env:"allow_native_diffs,opt[true,false]"`
	DartDefines      []string `env:"dart_defines,multiline"`
	DartDefineFiles  []string `env:"dart_define_files,multiline"`
	AdditionalParams string   `env:"additional_params"`

	IOSCodesign           bool   `env:"ios_codesign,opt[true,false]"`
	IOSCodesignIdentity   string `env:"ios_codesign_identity"`
	IOSExportMethod       string `env:"ios_export_method"`
	IOSExportOptionsPlist string `env:"ios_export_options_plist"`
	IOSMinLinkPercentage  string `env:"ios_min_link_percentage"`
	IOSAdditionalParams   string `env:"ios_additional_params"`

	AndroidAdditionalParams string `env:"android_additional_params"`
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

	if string(cfg.ShorebirdToken) == "" {
		failf("Process config: shorebird_token is empty. Set the 'Shorebird API token' input to a Shorebird Console API key (Account > API Keys), stored as a Bitrise Secret.")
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
		stdout, err := runShorebirdCommand(shorebirdBin, projectLocationAbs, args)
		if err != nil {
			failf("Run: shorebird patch failed for %s: %s", spec.displayName, err)
		}

		rv, pn := parseShorebirdOutput(stdout)
		if rv != "" {
			releaseVersion = rv
		}
		if pn != "" {
			patchNumber = pn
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

	if cfg.CacheLevel == "all" {
		fmt.Println()
		log.Infof("Collecting cache")

		if err := cacheCocoapodsDeps(projectLocationAbs); err != nil {
			log.Warnf("Failed to collect cocoapods cache, error: %s", err)
		}
		if err := cacheCarthageDeps(projectLocationAbs); err != nil {
			log.Warnf("Failed to collect carthage cache, error: %s", err)
		}
		if err := cacheAndroidDeps(projectLocationAbs); err != nil {
			log.Warnf("Failed to collect android cache, error: %s", err)
		}
		if err := cacheFlutterDeps(projectLocationAbs); err != nil {
			log.Warnf("Failed to collect flutter cache, error: %s", err)
		}
		if err := cacheShorebirdCLI(); err != nil {
			log.Warnf("Failed to collect shorebird CLI cache, error: %s", err)
		}
	}
}
