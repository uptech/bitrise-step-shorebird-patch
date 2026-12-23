# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [2.0.0] - 2026-12-23

Brings the Step up to date with Shorebird CLI 1.6.161, and applies the Bitrise StepLib review feedback the
Create Shorebird Release Step received
([bitrise-steplib#5223](https://github.com/bitrise-io/bitrise-steplib/pull/5223)). Major version bump
because inputs were renamed/removed.

### Changed
- **Breaking:** renamed list inputs to use the `_list` suffix, per Bitrise's step input guidelines:
  `dart_defines` -> `dart_define_list`, `dart_define_files` -> `dart_define_file_list`.
- **Breaking:** `shorebird_token` no longer defaults to `$SHOREBIRD_TOKEN` - it's now empty and must be set
  explicitly (e.g. to `$SHOREBIRD_TOKEN`).
- `shorebird_token` must be a Shorebird API key (`sb_api_...`): the Step now fails fast with a clear message
  for anything else, such as a legacy `shorebird login:ci` token, which the Shorebird CLI no longer accepts.
- `track` accepts custom track names, not only `stable`/`beta`/`staging`.
- `release_version` is no longer required when `patch_group` is set.
- Patches now run with Shorebird's `--json` output, so `SHOREBIRD_RELEASE_VERSION` and
  `SHOREBIRD_PATCH_NUMBER` are read from the CLI's JSON result instead of being scraped from its logs (still
  used as a fallback).
- Step title is now "Create Shorebird Patch".
- Updated the docs for patchable assets, build flag checks, Shorebird-managed patch signing and the iOS
  minimum link percentage default.

### Added
- `patch_group` input (`--patch-group`): patch every active release in a patch group at once. `latest` as
  `release_version` patches the whole group.
- Staged rollout inputs: `rollout_percentage` (`--rollout`), `rollout_steps` (`--rollout-steps`),
  `rollout_pause_weekends` (`--pause-weekends`) and `rollout_timezone` (`--timezone`).
- `allow_build_flag_diffs` (`--allow-build-flag-diffs`), `patch_key` (`--patch-key`), `split_debug_info`
  (`--split-debug-info`), `public_key_path` / `private_key_path` (`--public-key-path` /
  `--private-key-path`), `native_cache` (`--native-cache`) and `ios_share_debug_info`
  (`--share-debug-info`) inputs.
- `deps` block declaring `curl` and `git` (brew and apt_get).
- `SHOREBIRD_CLI_REVISION` output: the git revision of the Shorebird CLI used, for use in Save Cache keys
  so the `~/.shorebird` cache is refreshed whenever Shorebird updates.
- A Shorebird CLI restored from cache is now upgraded (`shorebird upgrade`) before use, so cached installs
  pick up new Shorebird releases like a fresh install does.
- StepLib icon under `assets/`.

### Removed
- **Breaking:** `cache_level` input and all built-in (legacy) caching. Use Bitrise's key-based caching
  Steps instead (Restore/Save Dart, Gradle, Cocoapods Cache, and Restore/Save Cache for `~/.shorebird`) -
  see the "Caching" section of the Step description.

## [1.0.0] - 2026-09-16

Initial release. Publishes a Shorebird OTA code push patch (`shorebird patch`) for an existing release.
Split out of the combined Shorebird Build step into a dedicated, single-purpose step closely mirroring
[docs.shorebird.dev/code-push/patch](https://docs.shorebird.dev/code-push/patch/).

### Added
- `platform` (`both`/`ios`/`android`), `release_version` (defaults to `latest`), `flavor`, `target`,
  `track`, `dry_run`, `allow_asset_diffs`, `allow_native_diffs` inputs, mirroring the docs' Options table.
- `ios_codesign`, `ios_codesign_identity`, `ios_export_method`, `ios_export_options_plist`,
  `ios_min_link_percentage` inputs, mirroring the docs' iOS-specific options.
- `dart_defines` / `dart_define_files` inputs for `--dart-define` / `--dart-define-from-file`.
- `ios_additional_params` / `android_additional_params` (forwarded to the underlying `flutter build` after
  a literal `--`) and a generic `additional_params` escape hatch for rarely-needed flags.
- Shorebird CLI install-or-restore handling (`~/.shorebird`), with a `shorebird.yaml` pre-flight check that
  fails with a clear, actionable error message if it's missing from the project root.
- iOS codesign-identity handling.
- Dependency caching (`cache_level: all`): pub packages, Android (Gradle), Cocoapods/Carthage, and the
  installed Shorebird CLI itself.
- Best-effort `SHOREBIRD_RELEASE_VERSION` / `SHOREBIRD_PATCH_NUMBER` outputs, parsed from the Shorebird
  CLI's stdout/stderr (it has no machine-readable output for `patch`).
- This Step never produces a build artifact and never exports anything to `$BITRISE_DEPLOY_DIR` - a runtime
  log banner warns against following it with a store-deployment Step.

[2.0.0]: https://github.com/uptech/bitrise-step-shorebird-patch/releases/tag/2.0.0
[1.0.0]: https://github.com/uptech/bitrise-step-shorebird-patch/releases/tag/1.0.0
