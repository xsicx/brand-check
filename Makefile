SHELL := /bin/bash

.PHONY: help

help:
	@echo "Available targets:"
	@IFS=$$'\n' ; \
	help_lines=($$(fgrep -h "##" $(MAKEFILE_LIST) | fgrep -v fgrep | sed -e 's/\\$$//')); \
	for help_line in $${help_lines[@]}; do \
		IFS=$$'#' ; \
		help_split=($$help_line) ; \
		help_command=$$(echo $${help_split[0]} | sed -e 's/^ *//' -e 's/ *$$//'); \
		help_info=$$(echo $${help_split[2]} | sed -e 's/^ *//' -e 's/ *$$//'); \
		printf " - %-20s %s\n" $$help_command $$help_info ; \
	done

test: ## Run tests
	@go mod tidy
	@go test ./...

lint: ## Run golang linter
	@go mod tidy
	@golangci-lint run