-- LLM provider/model self-service admin page (Phase 6 follow-up): lets an
-- admin add a provider API key and select which of that provider's real
-- models to expose, instead of a GitOps redeploy for every model change
-- (see litellm-gateway/configmap.yaml's store_model_in_db comment). This
-- table holds only non-secret metadata -- the provider API key is
-- forwarded through to LiteLLM (which encrypts it in its own database via
-- LITELLM_MASTER_KEY) and never stored here. Platform-level, not
-- tenant-scoped, so no RLS -- same as every other /admin/* resource in this
-- service (e.g. api_keys).
CREATE TABLE llm_provider_models (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider_type      TEXT NOT NULL,
    model_id           TEXT NOT NULL,
    display_name       TEXT NOT NULL,
    litellm_model_id   TEXT NOT NULL UNIQUE,
    added_by           UUID NOT NULL REFERENCES users(id),
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_llm_provider_models_provider_type ON llm_provider_models(provider_type);
