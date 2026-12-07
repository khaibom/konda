package store

import (
	"fmt"
	"log/slog"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

const qwenEmbeddingAlias = "ki-connect-qwen-embeddings"

type ontologyVectorLayout struct {
	property   string
	suffix     string
	dimensions int
	batchSize  int
}

func (c *Neo4jClient) ontologyVectors() ontologyVectorLayout {
	if c.liteLLMEmbeddingModel == qwenEmbeddingAlias {
		return ontologyVectorLayout{"embeddingQwen", "Qwen", 4096, 64}
	}
	return ontologyVectorLayout{"embedding", "", ontologyEmbeddingDimensions, BATCH_SIZE}
}

// ReindexOntologyEmbeddings fills the Qwen vector indexes in the base and session ontology databases.
func ReindexOntologyEmbeddings() error {
	if DbClient.embeddingConfigError != nil {
		return DbClient.embeddingConfigError
	}
	if DbClient.liteLLMEmbeddingClient == nil || DbClient.liteLLMEmbeddingModel != qwenEmbeddingAlias {
		return fmt.Errorf("set LITELLM_EMBEDDING_MODEL=%s to rebuild the Qwen ontology indexes", qwenEmbeddingAlias)
	}
	databases, err := neo4j.ExecuteQuery(DbClient.Ctx, DbClient.Driver, `
		SHOW DATABASES YIELD name, currentStatus
		WHERE name = $base OR name ENDS WITH $suffix
		RETURN name, currentStatus ORDER BY name
	`, map[string]any{"base": BASE_DB, "suffix": OntoExt}, neo4j.EagerResultTransformer, neo4j.ExecuteQueryWithDatabase("system"))
	if err != nil {
		return fmt.Errorf("list ontology databases: %w", err)
	}
	if len(databases.Records) == 0 {
		return fmt.Errorf("no ontology databases found")
	}
	for _, record := range databases.Records {
		value, _ := record.Get("name")
		database := toString(value)
		status, _ := record.Get("currentStatus")
		if status != "online" {
			return fmt.Errorf("ontology database %q is %v; bring it online and retry", database, status)
		}
		slog.Info("Rebuilding Qwen ontology embeddings", "database", database)
		lastReported := -0.1
		if err := CreateEmbeddings(database, func(progress float64, message string) {
			if progress >= lastReported+0.1 || progress == 1 {
				slog.Info(message, "database", database)
				lastReported = progress
			}
		}); err != nil {
			return fmt.Errorf("rebuild embeddings for %q: %w", database, err)
		}
		slog.Info("Qwen vector indexes ready", "database", database)
	}
	return nil
}

func ensureQwenVectorIndexes(session neo4j.SessionWithContext, layout ontologyVectorLayout) error {
	for _, index := range []struct{ name, label string }{
		{"resourceEmbeddings", "Resource"},
		{"classEmbeddings", "n4sch__Class"},
		{"relationshipEmbeddings", "n4sch__Relationship"},
	} {
		name := index.name + layout.suffix
		query := fmt.Sprintf(
			"CREATE VECTOR INDEX %s IF NOT EXISTS FOR (r:%s) ON (r.%s) OPTIONS {indexConfig: {`vector.dimensions`: %d, `vector.similarity_function`: 'cosine'}}",
			name, index.label, layout.property, layout.dimensions,
		)
		for _, command := range []string{query, "CALL db.awaitIndex($name, 300)"} {
			result, err := session.Run(DbClient.Ctx, command, map[string]any{"name": name})
			if err != nil {
				return fmt.Errorf("prepare index %q: %w", name, err)
			}
			if _, err := result.Consume(DbClient.Ctx); err != nil {
				return fmt.Errorf("prepare index %q: %w", name, err)
			}
		}
	}
	return nil
}
