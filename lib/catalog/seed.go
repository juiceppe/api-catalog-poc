package catalog

// Seed returns the 4 demo APIs the frontend ships with. Mirrors
// frontend/lib/seed.ts byte-for-byte: same names, owners, environments,
// descriptions, lifecycles, quality values, and createdAt timestamps so the
// CLI's `goose seed` output is interchangeable with the frontend's seedIfEmpty().
func Seed() []API {
	return []API{
		{
			ID:          BuildAPIID("orders-api", "team-orders", EnvironmentProduction),
			Name:        "orders-api",
			Type:        APITypeOpenAPI,
			Owner:       "team-orders",
			DataType:    DataTypeRestricted,
			Environment: EnvironmentProduction,
			Description: "Customer-facing order lifecycle: create, query, cancel.",
			Lifecycle:   LifecycleLive,
			Quality:     87,
			Source:      SourceSelfService,
			CreatedAt:   "2026-02-14T09:12:00.000Z",
		},
		{
			ID:          BuildAPIID("users-graphql", "team-identity", EnvironmentStaging),
			Name:        "users-graphql",
			Type:        APITypeGraphQL,
			Owner:       "team-identity",
			DataType:    DataTypeRestricted,
			Environment: EnvironmentStaging,
			Description: "Identity graph: users, organisations, group memberships.",
			Lifecycle:   LifecycleBeta,
			Quality:     72,
			Source:      SourceSelfService,
			CreatedAt:   "2026-03-02T14:40:00.000Z",
		},
		{
			ID:          BuildAPIID("events-stream", "team-platform", EnvironmentDevelopment),
			Name:        "events-stream",
			Type:        APITypeAsyncAPI,
			Owner:       "team-platform",
			DataType:    DataTypeInternal,
			Environment: EnvironmentDevelopment,
			Description: "Domain events: order.created, user.updated, payment.captured.",
			Lifecycle:   LifecycleExperimental,
			Quality:     54,
			Source:      SourceSelfService,
			CreatedAt:   "2026-04-21T11:05:00.000Z",
		},
		{
			ID:          BuildAPIID("payments-rpc", "team-payments", EnvironmentProduction),
			Name:        "payments-rpc",
			Type:        APITypeGRPC,
			Owner:       "team-payments",
			DataType:    DataTypeSecret,
			Environment: EnvironmentProduction,
			Description: "Internal payments service. Superseded by payments-v2.",
			Lifecycle:   LifecycleDeprecated,
			Quality:     41,
			Source:      SourceSelfService,
			CreatedAt:   "2025-11-08T16:30:00.000Z",
		},
	}
}
