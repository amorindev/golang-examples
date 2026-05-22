// API versions share the same gRPC server instance.
//
// Since protobuf registers files globally, using multiple versions
// with the same .proto filename (e.g. service.proto) causes a
// namespace conflict during initialization:
//
// panic: proto: file "service.proto" is already registered
//
// To avoid this, versioned proto files use unique filenames
// (e.g. service.proto → service_v2.proto) so both API versions
// can coexist and be registered at the same time.
