# Docker verification

The container includes the complete Go toolchain for the feature rollout evaluator, including segment matching, activation windows, weighted allocation, configuration import, and decision auditing.

```bash
./build_benzhi_docker.sh ygw-go-06-02:amd64 linux/amd64
./build_benzhi_docker.sh ygw-go-06-02:arm64 linux/arm64
docker run --rm -it ygw-go-06-02:amd64
go test ./...
go build ./...
go vet ./...
go run ./cmd/rollout-demo
```
