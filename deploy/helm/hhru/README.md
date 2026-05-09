# hhru Helm chart

Install (dev):

```bash
helm upgrade --install hhru ./deploy/helm/hhru -n hhru --create-namespace \
  --set global.imageRegistry=ghcr.io/your-org \
  --set env.DATABASE_URL=postgres://... \
  --set env.REDIS_URL=redis://... \
  --set env.RABBITMQ_URL=amqp://...
```

**Secrets**: use [Sealed Secrets](https://github.com/bitnami-labs/sealed-secrets) or External Secrets instead of putting credentials in `values.yaml`.

Images are built by CI to `ghcr.io/<org>/hhru-parser-{api,fetcher,detailer,aggregator,web}`.

The UI image must serve static files on port 80 (see `docker/Dockerfile.web`).
