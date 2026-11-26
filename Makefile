.PHONY: verify package-plugin audit source-manifest

verify:
	./scripts/verify.sh

package-plugin:
	./scripts/package-plugin.sh

audit:
	./scripts/audit-contracts.py contracts/platform-model-catalog.json contracts/gateway-catalog.json

source-manifest:
	./scripts/generate-source-manifest.sh
