.PHONY: test one bench lint tidy new

PKG ?= ./...

test:
	go test -count=1 ./...

one:
	go test -count=1 -v $(PKG)

bench:
	go test -bench=. -benchmem -count=1 $(PKG)

lint:
	staticcheck ./...

tidy:
	go mod tidy

# make new NAME=heap/kthlargest
new:
	@test -n "$(NAME)" || (echo "usage: make new NAME=heap/kthlargest"; exit 1)
	@mkdir -p $(NAME)
	@pkg=$$(basename $(NAME)); \
	sed "s/PACKAGE/$$pkg/g" templates/solution.go.tmpl > $(NAME)/solution.go; \
	sed "s/PACKAGE/$$pkg/g" templates/solution_test.go.tmpl > $(NAME)/solution_test.go
	@gofmt -w $(NAME)
	@echo "created $(NAME) — implement Solve(), rồi: make one PKG=./$(NAME)"
