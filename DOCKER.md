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

1. In `.env`, set `LITELLM_MASTER_KEY` to the generated value prefixed with `sk-`. Set `LITELLM_MODEL` to `ki-connect` or `openai` and `LITELLM_EMBEDDING_MODEL=ontology-embeddings`.
2. In `.env.litellm`, set `KONDA_OPENAI_API_KEY` for the example embedding model. If using KI:connect for suggestions, also set `KICONNECT_API_KEY`.
3. Keep the corresponding entries in `litellm.yaml` and remove unused suggestion models. If you already have a `litellm.yaml`, copy the `ontology-embeddings` entry from `litellm.example.yaml` into its `model_list`. For KI:connect, use the model's exact display name with the `openai/` prefix. [KI:connect API keys and models](https://help.itc.rwth-aachen.de/en/service/1808737e10424937b76e564ed15d8028/article/4f07ebbbc8c4477a8db9baa441494941/)

Use the same embedding model as your stored ontology vectors. The stock configuration expects `text-embedding-3-large` at 3072 dimensions. Switching embedding models requires regenerating the stored vectors, even when both models return 3072 values.

```sh
docker compose -f compose.yaml -f compose.litellm.yaml up --build -d
```

Open [http://localhost:5050](http://localhost:5050), or use the port set in `BACKEND_PORT`. The first start downloads images and initializes Neo4j. Only KONDA's web port is published to your computer.

To switch or add models, choose a `model_name` from `litellm.yaml` as `LITELLM_MODEL` in `.env`. To add a provider, copy its `model_list` entry from the [LiteLLM provider docs](https://docs.litellm.ai/docs/providers), give it a unique `model_name`, and put its credentials in `.env.litellm`. Recreate KONDA and LiteLLM to apply changes to the files:

```sh
docker compose -f compose.yaml -f compose.litellm.yaml up -d --force-recreate --no-deps litellm konda
```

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
