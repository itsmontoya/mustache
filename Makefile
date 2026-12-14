.PHONY: lint

lint:
	@output=$$(gofmt -l . 2>&1); status=$$?; \
	if [ -n "$$output" ]; then printf '%s\n' "$$output"; exit 1; fi; \
	exit $$status
	go vet ./...
	staticcheck ./...
	@dirs=$$(go list -f '{{.Dir}}' ./...) || exit $$?; \
	set --; \
	for dir in $$dirs; do set -- "$$@" "$$dir"/*.go; done; \
	output=$$(gopls check "$$@" 2>&1); status=$$?; \
	if [ -n "$$output" ]; then printf '%s\n' "$$output"; exit 1; fi; \
	exit $$status
