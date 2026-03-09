curl http://localhost:8090/healthz

curl -X POST http://localhost:8090/domains \
  -H "Content-Type: application/json" \
  -d '{"tenant_id":"tenant-atlas","hostname":"shop.atlas.example"}'

curl -X POST http://localhost:8090/domains/domain_0001/dns-proof \
  -H "Content-Type: application/json" \
  -d '{"value":"verify-domain_0001-shop-atlas-example"}'

curl http://localhost:8090/domains

curl http://localhost:8090/domains/domain_0001
