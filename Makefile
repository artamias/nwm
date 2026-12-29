.PHONY: build frontend backend release clean

build: frontend backend

frontend:
	cd frontend && npm ci && npm run build

backend:
	cd backend && go mod tidy && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ../build/nwm .

# build/nwm-release.tar.gz contains the binary, the static web assets and the deployment files.
release: build
	rm -rf build/web && cp -r frontend/dist build/web
	tar -C build -czf build/nwm-release.tar.gz nwm web -C .. deployment
	@echo "wrote build/nwm-release.tar.gz"

clean:
	rm -rf build frontend/dist
