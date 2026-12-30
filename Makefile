.PHONY: test test-openapi update-openapi lint race-test race-test-short fmt ci release force authors

# would be great to make the bash location portable but not sure how
SHELL = /bin/bash -o pipefail

STATICCHECK ?= staticcheck
version ?= minor
# Set this to a full twilio/twilio-oai commit ID before running make update-openapi.
TWILIO_OAI_REV := a3e114330c3a24cf88118553ce9d4c69b7c0b67c

test: lint
	go test ./...

test-openapi:
	go test -trimpath -short -count=1 -run '^TestOpenAPI$$' .

update-openapi:
	@set -euo pipefail; \
	tmp=$$(mktemp -d); \
	trap 'rm -rf "$$tmp"' EXIT; \
	mkdir -p "$$tmp/spec/json"; \
	for path in LICENSE spec/json/twilio_api_v2010.json; do \
		curl --fail --silent --show-error --location --user-agent "twilio-go-openapi/1.0" \
			"https://raw.githubusercontent.com/twilio/twilio-oai/$(TWILIO_OAI_REV)/$$path" \
			--output "$$tmp/$$path"; \
	done; \
	TWILIO_OAI_DIR="$$tmp" $(MAKE) test-openapi; \
	gzip --best --no-name --stdout "$$tmp/spec/json/twilio_api_v2010.json" > "$$tmp/twilio_api_v2010.json.gz"; \
	mv "$$tmp/LICENSE" "$$tmp/twilio_api_v2010.json.gz" testdata/twilio-oai/

lint: fmt
	go vet ./...
	$(STATICCHECK) -version
	@packages="$$(go list ./...)" || exit "$$?"; \
	if [ -z "$$packages" ]; then echo "go list ./... matched no packages" >&2; exit 1; fi; \
	set -- $$packages; \
	echo "$(STATICCHECK) $$# packages"; \
	$(STATICCHECK) "$$@"

race-test: lint
	go test -race ./...

race-test-short: lint
	go test -short -race ./...

fmt:
	go fmt ./...

ci: | $(DIFFER)
	# would love to run differ make authors here, but Github doesn't check out
	# the full history
	#
	# each differ invocation runs the command and fails the build if it leaves
	# a git diff, i.e. if the checked-in code is not already fixed/formatted.
	go run -v github.com/kevinburke/differ@latest go fix ./...
	go run -v github.com/kevinburke/differ@latest go fmt ./...
	go run -v github.com/kevinburke/differ@latest go run golang.org/x/tools/cmd/goimports@latest -w .
	$(MAKE) lint race-test-short

release: race-test-short
	go run -v github.com/kevinburke/differ@latest $(MAKE) authors
	go run -v github.com/kevinburke/differ@latest $(MAKE) fmt
	go run -v github.com/kevinburke/bump_version@latest --tag-prefix=v $(version) http.go

force: ;

AUTHORS.txt: .mailmap force
	go run -v github.com/kevinburke/write_mailmap@latest > AUTHORS.txt

authors: AUTHORS.txt
