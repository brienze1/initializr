# Quickstart: validating the s3 block

## In initializr

```bash
make templates-gomod                 # locks <base>+s3 and <base>+otel+s3, tidies every combination
make sync-skills
make bdd TAG=@s3                # generation scenarios of generate_s3.feature
make bdd TAG=@catalog                # 15 blocks, 10 available, s3 is blocks.9
make bdd TAG='@gate'                 # includes --with s3
make gate-full                       # the five s3 rows of @gate_full
make validate
```

Expected: everything green; `test/integration/testdata/golden/` unchanged (`git diff --stat` shows no golden file).

## In a generated repo

```bash
initializr new go --name orders --module github.com/acme/orders --with s3 --dir orders
cd orders && make setup && make validate && make bdd TAG=@items_attachments && make unit
```

Expected: `items_attachments.feature` passes against the in-process fake (see
[contracts/generated-s3-block.md](contracts/generated-s3-block.md)); no container is started.

## Local run against the stateless mock (manual, not part of the gate)

```bash
make compose-up && make run
# create an item, then:
curl -s -XPOST localhost:8080/v1/items/<id>/attachment/upload-url -H 'Authorization: Bearer …' -d '{"content_type":"application/pdf"}'
curl -s -XPUT '<url>' -H 'Content-Type: application/pdf' --data-binary @report.pdf      # 200 from Lyrebird
curl -s -XPOST localhost:8080/v1/items/<id>/attachment -d '{"upload_id":"<upload_id>","file_name":"report.pdf"}'
curl -s localhost:8080/v1/items/<id>/attachment/download-url                               # url → canned bytes
```

Expected: the item shows `attachment` with `application/pdf` and size `1024` (Lyrebird's canned Head), whatever was
uploaded — the local mock does not store data. Request/response contracts: [contracts/generated-http.md](contracts/generated-http.md).
