build-cli:
	go build -o capital-gains

build-image:
	docker build -t capital-gains -f Dockerfile .

test:
	go test ./... -coverprofile cover.out
	go tool cover -html=cover.out

