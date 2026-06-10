// Package catalog holds the goose-org API catalogue domain model and storage.
//
// It is transport-agnostic and depends on nothing outside the Go standard
// library plus gopkg.in/yaml.v3 (only for catalog-info parse/emit). The HTTP
// backend and the goose CLI both consume this package.
package catalog

// APIType mirrors frontend/lib/types.ts::APIType.
type APIType string

const (
	APITypeOpenAPI  APIType = "openapi"
	APITypeGraphQL  APIType = "graphql"
	APITypeGRPC     APIType = "grpc"
	APITypeAsyncAPI APIType = "asyncapi"
)

// Lifecycle mirrors frontend/lib/types.ts::Lifecycle.
type Lifecycle string

const (
	LifecycleExperimental Lifecycle = "experimental"
	LifecycleBeta         Lifecycle = "beta"
	LifecycleLive         Lifecycle = "live"
	LifecycleDeprecated   Lifecycle = "deprecated"
)

// DataType mirrors frontend/lib/types.ts::DataType.
type DataType string

const (
	DataTypePublic     DataType = "public"
	DataTypeInternal   DataType = "internal"
	DataTypeRestricted DataType = "restricted"
	DataTypeSecret     DataType = "secret"
)

// Environment mirrors frontend/lib/types.ts::Environment.
type Environment string

const (
	EnvironmentDevelopment Environment = "development"
	EnvironmentStaging     Environment = "staging"
	EnvironmentProduction  Environment = "production"
)

// APISource mirrors frontend/lib/types.ts::APISource.
type APISource string

const (
	SourceSelfService  APISource = "self-service"
	SourceLegacyUpload APISource = "legacy-upload"
)

// APISpec mirrors frontend/lib/types.ts::APISpec.
type APISpec struct {
	Raw           string `json:"raw"`
	Format        string `json:"format"`
	Title         string `json:"title,omitempty"`
	Version       string `json:"version,omitempty"`
	Description   string `json:"description,omitempty"`
	EndpointCount int    `json:"endpointCount,omitempty"`
	EndpointLabel string `json:"endpointLabel,omitempty"`
}

// API mirrors frontend/lib/types.ts::API. JSON tags match the TypeScript
// field names exactly so data/catalog.json is interchangeable with the
// localStorage payload the frontend writes.
type API struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Type        APIType     `json:"type"`
	Owner       string      `json:"owner"`
	DataType    DataType    `json:"dataType"`
	Environment Environment `json:"environment"`
	Description string      `json:"description"`
	Lifecycle   Lifecycle   `json:"lifecycle"`
	Quality     int         `json:"quality"`
	Source      APISource   `json:"source"`
	Spec        *APISpec    `json:"spec,omitempty"`
	CreatedAt   string      `json:"createdAt"`
}

// IsValidAPIType reports whether the value is one of the four known APITypes.
func IsValidAPIType(v APIType) bool {
	switch v {
	case APITypeOpenAPI, APITypeGraphQL, APITypeGRPC, APITypeAsyncAPI:
		return true
	}
	return false
}

// IsValidLifecycle reports whether the value is one of the four known Lifecycles.
func IsValidLifecycle(v Lifecycle) bool {
	switch v {
	case LifecycleExperimental, LifecycleBeta, LifecycleLive, LifecycleDeprecated:
		return true
	}
	return false
}

// IsValidDataType reports whether the value is one of the four known DataTypes.
func IsValidDataType(v DataType) bool {
	switch v {
	case DataTypePublic, DataTypeInternal, DataTypeRestricted, DataTypeSecret:
		return true
	}
	return false
}

// IsValidEnvironment reports whether the value is one of the three known Environments.
func IsValidEnvironment(v Environment) bool {
	switch v {
	case EnvironmentDevelopment, EnvironmentStaging, EnvironmentProduction:
		return true
	}
	return false
}
