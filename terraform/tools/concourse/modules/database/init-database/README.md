# Init DB user

We want to avoid passing around the master user for the RDS instance. This lambda is responsible for creating a new user and storing those credentials in AWS Secrets Manager. this new user will be the one that the application uses to interact with the database.

## Building & Deploying the Lambda

Recompile the Go binary before running Terraform whenever `.go` source files, `go.mod`, or `go.sum` change:

```bash
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -ldflags="-s -w" -o dist/bootstrap .
```

### Why a Manual `bootstrap` Build Is Required

* **`provided.al2023` entrypoint requirement:** AWS Lambda's `provided.al2023` OS-only runtime expects an executable named `bootstrap` at the root of the deployment `.zip`. Because Terraform's `archive_file` data source preserves the file's existing name on disk when zipping, the build outputs directly to `dist/bootstrap`.
* **Binary hash tracking:** Terraform computes `source_code_hash` from the zipped binary rather than `.go` source files. Editing Go code without recompiling leaves `dist/bootstrap` unchanged, meaning `terraform apply` would not detect or deploy the updated code. (Infrastructure-only Terraform changes do not require rebuilding as long as `dist/bootstrap` is already present on disk.)

### Build Flags

* `GOOS=linux GOARCH=arm64`: Cross-compiles for Linux on AWS Graviton2 (matches `architectures = ["arm64"]` in Terraform).
* `CGO_ENABLED=0`: Produces a statically linked binary with no host C library dependencies.
* `-tags lambda.norpc`: Strips legacy RPC code only used by the deprecated `go1.x` runtime, reducing binary size and cold-start overhead.
* `-ldflags="-s -w"`: Omits symbol and debug tables to shrink the deployment package.
