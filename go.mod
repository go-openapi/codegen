module github.com/go-openapi/codegen

go 1.26.0

require (
	github.com/go-openapi/codegen/mangling v0.0.11
	github.com/go-openapi/inflect v1.0.1
	github.com/go-openapi/swag/conv v0.29.3
	github.com/go-openapi/swag/pools v0.29.3
	github.com/go-openapi/testify/v2 v2.8.2
	golang.org/x/mod v0.43.0
	golang.org/x/tools v0.53.0
)

replace github.com/go-openapi/codegen/mangling => ./mangling

require (
	github.com/google/go-cmp v0.7.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
)
