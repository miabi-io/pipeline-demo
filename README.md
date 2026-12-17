# pipeline-demo

A small Go web app that shows its own version, built and deployed by a [Miabi](https://github.com/miabi-io/miabi) pipeline.

- `.miabi/pipeline.yaml` runs the tests, builds the image with the run's version and deploys it, on every push to `main`.
- Commit messages pick the version: `fix:` is a patch, `feat:` a minor.

Used in the Miabi video tutorial on pipelines. Docs: https://docs.miabi.io/docs/cicd/pipelines
