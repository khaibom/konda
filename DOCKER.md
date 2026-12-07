# Run KONDA with Docker Compose

Start Docker Desktop (or Docker Engine with Docker Compose v2). Run these commands from the KONDA directory, where `compose.yaml` lives. From the parent repository, run `cd konda`.

```sh
docker compose version
cp -n .env.example .env
```

Set `NEO4J_PASSWORD` in `.env` to a password of at least eight characters.

## Use LiteLLM

LiteLLM handles AI suggestions and ontology embeddings whenever `LITELLM_BASE_URL` is set. Compose sets it for you.

```sh
cp -n litellm.example.yaml litellm.yaml
cp -n .env.litellm.example .env.litellm
openssl rand -hex 32
```

1. In `.env`, set `LITELLM_MASTER_KEY` to the generated value prefixed with `sk-`. Set `LITELLM_MODEL` to a KI:connect alias from the table below or to `openai` for direct OpenAI access through LiteLLM. Set `LITELLM_EMBEDDING_MODEL=ontology-embeddings`.
2. In `.env.litellm`, set `KONDA_OPENAI_API_KEY` for the example embedding model. If using KI:connect for suggestions, also set `KICONNECT_API_KEY`.
3. Keep the corresponding entries in `litellm.yaml` and remove unused suggestion models. If you already have a `litellm.yaml`, copy any missing entries you need from `litellm.example.yaml` into its `model_list`.

| KI:connect model | Set `LITELLM_MODEL` to |
| --- | --- |
| Mistral Small 4 119b | `ki-connect-mistral` |
| Qwen 3.8 27B | `ki-connect-qwen` |
| OpenAI GPT OSS 120B | `ki-connect` |
| OpenAI GPT-6 Luna | `ki-connect-luna` |
| OpenAI GPT-6 Sol | `ki-connect-sol` |
| OpenAI GPT-6 Astra | `ki-connect-astra` |

If KI:connect reports that a model is unavailable, check the IDs returned by its authenticated `GET /api/v1/models` endpoint for your API key. Use the returned ID after the `openai/` prefix in `litellm.yaml`, for example `openai/gpt-oss-120b`. [KI:connect API reference](https://chat.kiconnect.nrw/app/api-docs/)

The supplied ontology database uses `ontology-embeddings` (OpenAI `text-embedding-3-large` at 3072 dimensions). See [Using only KI:connect](#using-only-kiconnect) if you want to use your KI:connect key for embeddings as well.

```sh
docker compose -f compose.yaml -f compose.litellm.yaml up --build -d
```

Open [http://localhost:5050](http://localhost:5050), or use the port set in `BACKEND_PORT`. The first start downloads images and initializes Neo4j. Only KONDA's web port is published to your computer.

To switch or add models, choose a `model_name` from `litellm.yaml` as `LITELLM_MODEL` in `.env`. To add a provider, copy its `model_list` entry from the [LiteLLM provider docs](https://docs.litellm.ai/docs/providers), give it a unique `model_name`, and put its credentials in `.env.litellm`. Recreate KONDA and LiteLLM to apply changes to the files:

```sh
docker compose -f compose.yaml -f compose.litellm.yaml up -d --force-recreate --no-deps litellm konda
```

### Using only KI:connect

The template includes `ki-connect-qwen-embeddings`, which uses the same `KICONNECT_API_KEY` as the KI:connect text models. Qwen returns 4096 dimensions. KONDA stores those vectors in separate Neo4j indexes and keeps the original 3072-dimension vectors.

1. Copy the `ki-connect-qwen-embeddings` entry into your local `litellm.yaml`. In `.env`, set `LITELLM_EMBEDDING_MODEL=ki-connect-qwen-embeddings` and choose a KI:connect alias for `LITELLM_MODEL`. Keep `KICONNECT_API_KEY` in `.env.litellm` and remove unused direct OpenAI entries from `litellm.yaml`.
2. From the KONDA directory, rebuild the app, reload the gateway, and generate the Qwen vectors:

   ```sh
   docker compose -f compose.yaml -f compose.litellm.yaml build konda
   docker compose -f compose.yaml -f compose.litellm.yaml up -d --force-recreate --wait litellm
   docker compose -f compose.yaml -f compose.litellm.yaml run --rm konda reindex-ontologies
   docker compose -f compose.yaml -f compose.litellm.yaml up -d konda
   ```

The command processes the supplied database and existing session ontologies. If interrupted, rerun `reindex-ontologies` to fill the missing vectors. Later ontology uploads are indexed as part of the usual workflow.

## Use Azure OpenAI directly

Leave `LITELLM_BASE_URL` unset. Fill in `AOAI_CHAT_COMPLETIONS_*` and the Azure embedding settings `NEO4J_GENAI_*` in `.env`, then use the base Compose file:

```sh
docker compose up --build -d
```

If you're switching from LiteLLM, bring down that stack first using both Compose files, as shown below.

## Check status, view logs, and stop

```sh
docker compose -f compose.yaml -f compose.litellm.yaml ps
docker compose -f compose.yaml -f compose.litellm.yaml logs --tail=100 konda neo4j litellm
docker compose -f compose.yaml -f compose.litellm.yaml down
```

For the Azure setup, omit both `-f` arguments and leave out `litellm` in the logs command. `down` preserves the named volumes. Adding `-v` deletes the volumes that hold KONDA workspaces and Neo4j data.

Keep both environment files local. To check the Compose files without printing resolved secrets, use `docker compose -f compose.yaml -f compose.litellm.yaml config --quiet`.
