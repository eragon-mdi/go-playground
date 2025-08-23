GITHUB_PATH=github.com/eragon-mdi/go-playground

lint:
	golangci-lint run ./...

update-work:
	@find . -maxdepth 3 -type f -name 'go.mod' -exec dirname {} \; | xargs go work use

new-work:
ifndef NAME
	$(error NAME is not set. Usage: make new-work NAME=<module_name>)
endif
	@if ! echo "$(NAME)" | grep -Eq '^[a-zA-Z0-9-]+$$'; then \
		echo "Error: NAME must contain only letters, digits or '-'"; exit 1; \
	fi
	@bash -c '\
	set -e; \
	mkdir -p "$(NAME)"; \
	cd "$(NAME)"; \
	go mod init $(GITHUB_PATH)/$(NAME); \
	echo "package $(NAME)" > "$(NAME).go"; \
	echo "Module $(NAME) created."; \
	echo "Files:"; ls -l; \
	cd ..; \
	go work use "$(NAME)"; \
	'

new-work-version:
ifndef MODULE
	$(error MODULE is not set. Usage: make new-work-version MODULE=<module_name>)
endif
	@bash -c '\
	set -e; \
	BASE="$(MODULE)"; \
	MAX=$$(ls -d $$BASE/v* 2>/dev/null | sed "s#.*/v##" | sort -V | tail -n1); \
	if [ -z "$$MAX" ]; then NEWVER=v2; else NUM=$(($$MAX + 1)); NEWVER=v$$NUM; fi; \
	VERDIR=$$BASE/$$NEWVER; \
	mkdir -p "$$VERDIR"; \
	cd "$$VERDIR"; \
	go mod init $(GITHUB_PATH)/$(MODULE)/$$NEWVER; \
	echo "package $(MODULE)" > $(MODULE).go; \
	echo "Module $(MODULE)/$$NEWVER created."; \
	echo "Files:"; ls -l; \
	cd ../..; \
	go work use "$$VERDIR"; \
	'


