# FLAKEHUNT

## Background

**Flakehunt** is a go service that pulls GH Actions workflow runs across an org, finds tests that pass and fail on the
same commit, stores the result in postGres, and serves them through an HTTP API.