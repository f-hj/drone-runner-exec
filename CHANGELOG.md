The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]
### Changed
- upgraded to go 1.25 and refreshed all dependencies
- upgraded `runner-go` to 1.13.0, `kardianos/service` to 1.3.0
- moved to the maintained `alecthomas/kingpin/v2` and `go.uber.org/mock` module paths

### Fixed
- on macOS, append the homebrew directories to the `PATH` of a pipeline started
  by the service, since launchd provides only a minimal `PATH`. An explicit
  `DRONE_RUNNER_PATH` still takes precedence.
- on macOS, write the launchd stdout and stderr files to `~/Library/Logs`
  (`/var/log` for a system service) instead of the home directory.

### Added
- defined pipeline scheme
- created pipeline parser
- created pipeline runner
- enabled runner dashboard
- enabled secret plugins
- optional concurrency limits
- optional repository filters
- official support for linux
- official support for darwin
- official support for windows
