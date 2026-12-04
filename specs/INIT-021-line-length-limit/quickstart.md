# Quickstart: verify the 150-character line limit

Prerequisites: Go toolchain, network for `make setup` (installs pinned tools), repo built (`make build`).

1. Fast checks (no network):

   ```bash
   make bdd TAG=@line_length
   ```

   Expect green: generated Makefile/`.editorconfig`/docs content, and `gofmt -l .` empty for the sampled combinations.

2. Clean on arrival, one combination by hand:

   ```bash
   ./initializr new go --name orders --module github.com/acme/orders --with postgres,redis,sqs,http-client --dir /tmp/o
   cd /tmp/o && git init -q && git add -A && git commit -qm generated
   make setup && make validate && git diff --exit-code --stat   # exit 0, no output
   ```

3. Wrapping works on new code:

   ```bash
   make bdd TAG=@line_length_wrap
   ```

4. Full gate (every combination, includes the clean-tree check):

   ```bash
   make bdd        # @gate rows
   make gate-full  # @gate_full rows
   ```

5. Golden and skill drift:

   ```bash
   make bdd TAG=@golden_default
   make bdd TAG=@skill_drift
   ```
