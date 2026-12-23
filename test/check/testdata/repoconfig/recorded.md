## Go
CI checks:
- echo first-check (CI: ci.yml:3)
- CI only: image build (CI: ci.yml:9), needs the registry
- echo broken; exit 3
CI sources: ci.yml
Domains: none
Waivers:
- golangci-lint: not under test
Updated: 2000-01-01

## Branch
CI checks:
- echo from another section
