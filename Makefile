.PHONY: build-app build-test api api-check

# Build the server to bin/minidns.
build-app:
	cd app && go build -o ../bin/minidns ./cmd/minidns

# Build and run the tests.
build-test:
	cd app && go test -race ./...

api_yaml := app/api/openapi/openapi.yaml
api_json := app/api/openapi.gen.json
api_check := bin/openapi.check.json
# A development dependency of the web UI. Without the settings it would report its use and look for updates.
redocly := REDOCLY_TELEMETRY=off REDOCLY_SUPPRESS_UPDATE_NOTICE=true ui/svelte/node_modules/.bin/redocly
redocly_config := --config app/api/openapi/redocly.yaml

# Check the description of the API, and write the files that are made from it. Run `npm ci` in ui/svelte/ first.
# Not every gzip writes the same bytes, so a file with the right content is left as it is.
api:
	$(redocly) lint $(redocly_config) $(api_yaml)
	$(redocly) bundle $(redocly_config) $(api_yaml) --output $(api_json)
	gunzip -c $(api_json).gz | cmp -s - $(api_json) || gzip -9nc $(api_json) > $(api_json).gz

# Fail if the description has errors, or if `make api` would change a file.
api-check:
	$(redocly) lint $(redocly_config) $(api_yaml)
	$(redocly) bundle $(redocly_config) $(api_yaml) --output $(api_check)
	cmp $(api_check) $(api_json)
	gunzip -c $(api_json).gz | cmp - $(api_json)
