# collector/seed

The shared `collector seed` subcommand. A collector image runs it from an init
container to install its own executable and manifest into the component home.

```go
if len(args) > 0 && args[0] == "seed" {
    exe, err := os.Executable()
    if err == nil {
        err = seed.Run(args[1:], os.Stdout, os.Getenv, exe, collector.ManifestYAML())
    }
    // errors.Is(err, seed.ErrUsage) -> exit 2; any other error -> exit 1.
}
```

| Symbol | Purpose |
| --- | --- |
| `ParseArgs`, `SelectImageRef` | `--dest DIR [--image-ref REF]`, `COLLECTOR_IMAGE_REF` fallback, one trailing newline trimmed. |
| `ImageRefPattern`, `ManifestFor`, `StampImageRef` | Validate `repository@sha256:<64 hex>` and write it into the manifest's one artifact `image:` line byte for byte. |
| `Install`, `Options`, `Report` | Idempotent atomic copy of the binary (0755) and manifest (0644). |
| `Run` | Parse, stamp, install, print. |
| `ErrUsage`, `ErrInvalidImageRef`, `ErrManifestImage` | Match with `errors.Is`. Messages never echo the reference or a path. |

The manifest must declare exactly one artifact image; stamping fails closed
otherwise, so a stamp is never dropped or applied twice. Run
`GOWORK=off go test -race ./seed` from `collector/`.
