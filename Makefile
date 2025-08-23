GITHUB_PATH=github.com/eragon-mdi/go-playground

lint:
	@bash -c 'rc=0; \
	for d in $$(find . -type f -name "go.mod" -exec dirname {} \; | sort -u); do \
	  echo "===== lint: $$d ====="; \
	  (cd "$$d" && golangci-lint run ./...) || rc=$$?; \
	done; \
	exit $$rc'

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

# usage: make release-module MODULE=semaphore/v2
release-module:
ifndef M
	$(error MODULE is not set. Usage: make release-module M=<module_path>)
endif
	@$(MAKE) -s commit-module MODULE=$(M)
	@$(MAKE) -s tag-module MODULE=$(M)
	@$(MAKE) -s push-module MODULE=$(M)
	@echo "Release process finished for $(M)"

commit-module:
ifndef MODULE
	$(error MODULE is not set. Usage: make commit-module MODULE=<module_name>)
endif
	@git add $(MODULE) go.work
	@git commit
	@echo "Committed $(MODULE) and updated go.work"

# usage: make tag-module MODULE=semaphore/v2
tag-module:
ifndef MODULE
	$(error MODULE is not set. Usage: make tag-module MODULE=<module_path>)
endif
	@bash -c '\
		MOD="$(MODULE)"; \
		CLEAN_MODULE=$$(echo "$$MOD" | sed "s:/*$$::"); \
		LAST_TAG=$$(git tag -l "$$CLEAN_MODULE*" | sort -V | tail -n1); \
		if [ -z "$$LAST_TAG" ]; then \
			echo "No previous tag found for $$CLEAN_MODULE"; \
		else \
			echo "Last tag for $$CLEAN_MODULE: $$LAST_TAG"; \
		fi; \
		read -p "Enter new tag for $$CLEAN_MODULE: " NEW_TAG; \
		git tag "$$CLEAN_MODULE/$$NEW_TAG"; \
		echo "Tagged $$CLEAN_MODULE/$$NEW_TAG"; \
	'

# usage: make push-module MODULE=semaphore
push-module:
ifndef MODULE
	$(error MODULE is not set. Usage: make push-module MODULE=<module_name>)
endif
	@git push origin $$(git tag -l "$(MODULE)/*" | tail -n1)
	@echo "Pushed commits and latest tag for $(MODULE) to origin"