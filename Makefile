# Usage:
#   make build                 build plugins for all days
#   make build DAY=3           build one day
#   make run DAY=3 [INPUT=example-part1-01] [ARGS="a b"]
#   make test [DAY=3]          test one day, or all days

DAYS    := $(sort $(patsubst %/,%,$(wildcard day*/)))
INPUT   ?= task
ARGS    ?=

ifdef DAY
TARGETS := plugin/day$(DAY).so
PKGS    := ./day$(DAY)/
else
TARGETS := $(DAYS:%=plugin/%.so)
PKGS    := $(DAYS:%=./%/)
endif

.PHONY: build run test clean check-day

build: $(TARGETS)

# Rebuild a plugin only when its day's Go sources change.
.SECONDEXPANSION:
plugin/%.so: $$(wildcard %/*.go)
	go build -buildmode=plugin -o $@ ./$*

run: check-day build
	go run runner.go $(DAY) $(ARGS) < day$(DAY)/testdata/$(INPUT)

test:
	go test $(PKGS)

clean:
	rm -f plugin/*.so

check-day:
	@test -n "$(DAY)" || { echo "DAY is required, e.g. make $(MAKECMDGOALS) DAY=3"; exit 1; }
