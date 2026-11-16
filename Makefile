TAG ?= ~@gate_full
BDD_TIMEOUT ?= 90m

.PHONY: bdd bdd-fast gate-full

bdd:
	go test ./test/integration/steps/ -count=1 -timeout $(BDD_TIMEOUT) -scenarios="$(TAG)"

bdd-fast:
	$(MAKE) bdd TAG="~@gate && ~@gate_full"

gate-full:
	$(MAKE) bdd TAG="@gate_full"
