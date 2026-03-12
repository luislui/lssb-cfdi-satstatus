package version

// Version is the application version. Can be overridden at build time with:
//   go build -ldflags "-X lssb-cfdi-satstatus/internal/version.Version=1.0.1" ./cmd/server
var Version = "1.0.0"
