# plugins/proto - Protocol Buffers Plugin

## Overview

The `proto` plugin generates Protocol Buffers definitions and gRPC services from GoMeta models.

## Features

- Generate .proto files from Go models
- gRPC service definitions
- gRPC server and client code
- Protocol buffer serialization

## Configuration

```yaml
# gometa.yaml
plugins:
  proto:
    enabled: true
    output_dir: "./proto"
    grpc: true
```

## Generated Files

- `*.proto` - Protocol buffer definitions
- `*_grpc.go` - gRPC service implementations
- `*.pb.go` - Generated protobuf code

## Usage

```bash
gometa plugin enable proto
gometa compile
```

## See Also

- [../README.md](../README.md) - Plugin system
- [../../PLUGIN_DEVELOPMENT_GUIDE.md](../../PLUGIN_DEVELOPMENT_GUIDE.md) - Plugin guide
