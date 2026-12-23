### Examples

Publish a patch for the latest release to the staging track, to test before promoting it to stable.
`SHOREBIRD_TOKEN` is a Secret holding a Shorebird Console API key:

```yaml
steps:
- git-clone@8: {}
- git::https://github.com/uptech/bitrise-step-shorebird-patch.git@2.0.0:
    inputs:
    - shorebird_token: $SHOREBIRD_TOKEN
    - track: staging
```

Patch a specific release of one flavor on Android, straight to stable:

```yaml
- git::https://github.com/uptech/bitrise-step-shorebird-patch.git@2.0.0:
    inputs:
    - shorebird_token: $SHOREBIRD_TOKEN
    - platform: android
    - flavor: prod
    - release_version: 1.2.3+45
    - track: stable
```

Roll a patch out gradually, starting with 10% of devices:

```yaml
- git::https://github.com/uptech/bitrise-step-shorebird-patch.git@2.0.0:
    inputs:
    - shorebird_token: $SHOREBIRD_TOKEN
    - track: stable
    - rollout_percentage: "10"
```

Patch every active release in a patch group:

```yaml
- git::https://github.com/uptech/bitrise-step-shorebird-patch.git@2.0.0:
    inputs:
    - shorebird_token: $SHOREBIRD_TOKEN
    - patch_group: white-label
    - track: stable
```

Check that a patch builds without publishing it:

```yaml
- git::https://github.com/uptech/bitrise-step-shorebird-patch.git@2.0.0:
    inputs:
    - shorebird_token: $SHOREBIRD_TOKEN
    - dry_run: "true"
```
