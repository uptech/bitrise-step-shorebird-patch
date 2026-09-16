# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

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

[1.0.0]: https://github.com/uptech/bitrise-step-shorebird-patch/releases/tag/1.0.0
