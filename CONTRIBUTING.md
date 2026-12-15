# Contributing

Thanks for taking the time to contribute! 🎉
Bug reports, ideas, docs fixes and pull requests are all welcome, big or small.

By participating you agree to abide by our [Code of Conduct](CODE_OF_CONDUCT.md).

## Reporting bugs and requesting features

Before opening an issue, please search the [existing ones](https://github.com/chialab/aws-ecr-get-login-password/issues): someone may have already reported it.
When you open a new one, the issue templates will ask for what we need to help you quickly.

**Never paste passwords or AWS credentials in an issue**, and feel free to redact your account ID.

Found a security issue? Please don't open a public issue: follow [SECURITY.md](SECURITY.md) instead.

## Development setup

You need the Go version declared in [`go.mod`](go.mod).
Alternatively, open the repository in the provided [dev container](.devcontainer/devcontainer.json) (VS Code, GitHub Codespaces, …) and you're ready to go.

Linters used by CI are optional locally, since CI runs them anyway.
To run them yourself, install them with the method you prefer:

- [golangci-lint](https://golangci-lint.run/docs/welcome/install/local/)
- [zizmor](https://docs.zizmor.sh/installation/)

## Before opening a pull request

Please make sure these pass:

```sh
go test -race ./...
golangci-lint fmt && golangci-lint run
go tool govulncheck ./...
zizmor --persona=pedantic .   # only if you touched .github/
```

### Integration tests

Integration tests send real ECR API calls to [AWS Emulator](https://docs.aws.amazon.com/emulator/latest/userguide/), never to AWS: they refuse to run against any account but the emulator's `000000000000`.
They check that the printed password logs in to the emulator's registry, and that a wrong one doesn't.
They need Docker; the emulator runs on loopback only, with telemetry off:

```sh
docker build -t aws-emulator testdata/aws-emulator
mkdir -p ~/.aws/emulator/9297
docker run -d --rm --name aws-emulator --cap-drop ALL --security-opt no-new-privileges --read-only \
  -e EMULATOR_TELEMETRY=off -p 127.0.0.1:9297:9297 \
  -v ~/.aws/emulator/9297:/home/emulator/.aws/emulator/9297 aws-emulator --idle-timeout 1800
until [ -s ~/.aws/emulator/9297/ca.pem ]; do sleep 1; done
curl -sf --retry 30 --retry-delay 1 --retry-all-errors --cacert ~/.aws/emulator/9297/ca.pem \
  https://127.0.0.1:9297/__admin/health

env -u AWS_ACCESS_KEY_ID -u AWS_SECRET_ACCESS_KEY -u AWS_SESSION_TOKEN -u AWS_PROFILE \
  AWS_ENDPOINT_URL=https://127.0.0.1:9297 AWS_REGION=us-east-1 AWS_EC2_METADATA_DISABLED=true \
  AWS_SHARED_CREDENTIALS_FILE="$HOME/.aws/emulator/9297/emulator_credentials" \
  AWS_CONFIG_FILE="$HOME/.aws/emulator/9297/config" AWS_CA_BUNDLE="$HOME/.aws/emulator/9297/ca.pem" \
  go test -tags integration -run TestIntegration -count=1 -v ./...

docker stop aws-emulator
```

Rebuild the image with `--pull --no-cache` now and then: the emulator is always installed from its latest release.

A few guidelines:

- Keep pull requests focused: one change per PR is easier to review.
- Add or update tests for any behavior change. Unit tests are table-driven, run in parallel, and never call AWS; integration tests cover what the registry accepts.
- Linters run with (almost) everything enabled. If a finding is a false positive, silence it with a `//nolint:<linter> // <reason>` comment: the reason is mandatory.
- New dependencies must be allowed explicitly in the `depguard` rules of [`.golangci.yml`](.golangci.yml): please discuss them in an issue first, as the goal is a small, self-contained binary.
- Update the [README](README.md) when you change options or behavior.

## Releases

Maintainers release by pushing a signed `vX.Y.Z` tag. GoReleaser then publishes the binaries and Linux packages to GitHub Releases and the multi-arch image to GHCR.

Thanks again for helping make `aws-ecr-get-login-password` better! 💚
