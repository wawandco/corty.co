Corty.co
=====

Corty.co is a tiny and Open Source URL shortener service written in Go.

![App](app.png)

Tools
--------
- [Go 1.24+](https://golang.org/dl/)
- [Tailwind CLI helper](https://github.com/leapkit/leapkit) for rebuilding CSS in development
	- Install with `go tool tailo download`
- [Leapkit](https://github.com/leapkit/leapkit)
- [Htmx](https://htmx.org/)
- [Gomponents](https://github.com/maragu/gomponents)
- [Gomui](https://github.com/wawandco/gomui)
- [Lucide](https://github.com/lucide-icons/lucide)
- [Beszel](https://beszel.dev/guide/getting-started)

Features
--------
- Shorten long URLs
- Redirect shortened URLs to original URLs
- Simple and clean codebase
- Easy to set up and run
- Uses SHA-256 hashing for URL shortening

Quickstart (local)
--------
1) Install deps: `go mod download`
2) Create a database and run migrations: `go tool db create && go tool db migrate`
3) Run the app: `go tool dev --watch.extensions=.go,.css,.js`
4) Visit http://localhost:3000 and paste a URL you want to short.

Docker
--------
- Build: `docker build -t cortyco .`
- Run: `docker run --rm -p 3000:3000 cortyco`

Observability
--------
- [Beszel](https://beszel.dev/guide/getting-started)
- Run: `$ docker compose up -d`
- Open: `http://localhost:8090`

![Dashboard](cortyco.png)