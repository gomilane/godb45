.PHONY: clean tidy vendor test
.ONESHELL:

GO:=go
RM:=rm -rf
BUILDIR:=build

clean:
	@$(RM) -rf $(BUILDIR)
	@$(GO) clean -r

tidy:
	@$(GO) mod tidy

vendor:
	@$(GO) mod vendor

test:
	@$(GO) test -v -cover -timeout 5s ./...