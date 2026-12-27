module github.com/csmarckitus/calyx/packages/client-sdk/go

go 1.26.0

replace github.com/csmarckitus/calyx/packages/shared-types/go => ../../shared-types/go

require (
	github.com/csmarckitus/calyx/packages/shared-types/go v0.0.0-00010101000000-000000000000
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261221170044-6871568f69e5
	google.golang.org/grpc v1.86.0
	google.golang.org/protobuf v1.36.12
)

require (
	golang.org/x/net v0.60.0 // indirect
	golang.org/x/sys v0.48.0 // indirect
	golang.org/x/text v0.42.0 // indirect
)
