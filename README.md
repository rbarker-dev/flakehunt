# FLAKEHUNT

**Flakehunt** is a go service that pulls GH Actions workflow runs across an org, finds tests that pass and fail on the
same commit, stores the result in postGres, and serves them through an HTTP API.

A flake is a test that typically passes but will ocassionally fail seemingly for no reason or a test that fails
initially but passes on a subsequent run.

The Flakehunt project is being developed via the [milestone plan in the repository](https://github.com/rbarker-dev/flakehunt/milestones).
