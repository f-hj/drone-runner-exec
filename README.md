# drone-runner-exec

The `exec` runner executes pipelines directly on the host machine. This runner is intended for workloads that are not suitable for running inside containers. This requires Drone server `1.2.3` or higher.

Documentation:<br/>
https://docs.drone.io/runner/exec/overview/

## macOS

Requires Go `1.25` or higher to build. Both `amd64` and `arm64` are supported.

When the runner is installed as a service, launchd starts it with a minimal
`PATH` (`/usr/bin:/bin:/usr/sbin:/sbin`) that excludes the directories used by
Homebrew. The runner therefore appends `/opt/homebrew/{bin,sbin}` and
`/usr/local/{bin,sbin}` so that pipelines resolve the same commands as an
interactive shell. Set `DRONE_RUNNER_PATH` to define the `PATH` yourself, which
disables this behaviour.

The service writes its stdout and stderr to `~/Library/Logs` when installed as a
user agent, or to `/var/log` when installed as root.

Technical Support:<br/>
https://community.harness.io/

Issue Tracker and Roadmap:<br/>
https://trello.com/b/ttae5E5o/drone
