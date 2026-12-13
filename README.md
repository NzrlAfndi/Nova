# Nova

A lightweight, full-stack Go and TSX web framework engineered for speed, simplicity, and zero `node_modules` overhead. Nova combines Go 1.22+ `net/http` routing, embedded `esbuild` compilation, server-side SEO injection, and automatic API route code generation into a single cohesive workflow.

## Key Features

- **Zero `node_modules` Architecture:** Bundles TypeScript and TSX directly in Go via `esbuild` and resolves UI dependencies cleanly through browser `importmap`.
- **File-Based App Router:** Maps `src/app/**/page.tsx` automatically to URL routes, including support for dynamic segments (`[id]`) and route groups (`(group)`).
- **Automatic API Code Generation:** Scans `src/app/api/**/route.go` for exported HTTP handlers (`GET`, `POST`, `PUT`, `PATCH`, `DELETE`) and generates `nova_routes_gen.go` automatically.
- **Server-Side SEO & Metadata:** Injects `<title>`, meta descriptions, Open Graph tags, canonical URLs, and JSON-LD structured data on the server from static TSX exports or dynamic Go controllers.
- **Built-In CLI Generators:** Scaffold pages, API routes, and controllers directly from your project binary without external global tools.
- **Live Rebuild & Auto-Reload:** Watches `src/` for changes, recompiles TSX bundles on the fly, and refreshes active browser sessions automatically.
- **Single-Binary Production Builds:** Compiles frontend assets and the Go HTTP server into one standalone executable.

## Requirements

- **Go** `1.22` or higher

## Quick Start

Initialize a new Nova application using the official scaffolding CLI:

```bash
go run [github.com/NzrlAfndi/Nova/cmd/create-nova@latest](https://github.com/NzrlAfndi/Nova/cmd/create-nova@latest) my-nova-app
cd my-nova-app
go run . dev
```

Once the development server starts, open `http://localhost:8080` in your browser.

## Project Structure

```text
my-nova-app/
├── main.go                        # Application entry point
├── nova_routes_gen.go             # Auto-generated API route registry (do not edit)
├── tsconfig.json                  # TypeScript & JSX runtime configuration
├── public/                        # Static assets served at /public/*
└── src/
    ├── app/
    │   ├── page.tsx               # Root page (/)
    │   └── api/
    │       ├── health/
    │       │   └── route.go       # Health check endpoint (GET /api/health)
    │       └── home/
    │           └── route.go       # Sample controller endpoint (GET /api/home)
    ├── components/
    │   └── StatusCard.tsx         # Reusable TSX UI component
    ├── controllers/
    │   └── home.go                # Business logic controller
    └── db/
        └── schema.prisma          # Database schema definition
```

## CLI Commands

Run framework commands directly from your project root:

| Command | Description |
| :--- | :--- |
| `go run . dev` | Start the development server with TSX bundling and live reload |
| `go run . build` | Compile production TSX bundles and build a standalone Go binary (`./dist/app`) |
| `go run . make:page <route>` | Generate a new page component at `src/app/<route>/page.tsx` |
| `go run . make:api <route>` | Generate and register a new API endpoint at `src/app/api/<route>/route.go` |
| `go run . make:controller <name>` | Generate a new controller struct at `src/controllers/<name>.go` |
| `go run . db:push` | Synchronize `src/db/schema.prisma` with your database |
| `go run . help` | Display available CLI commands |

## Routing & Controllers

### Creating an API Endpoint

Export standard HTTP method functions (`GET`, `POST`, `PUT`, `PATCH`, `DELETE`) accepting `*nova.Context` inside `src/app/api/<endpoint>/route.go`:

```go
package users

import "[github.com/NzrlAfndi/Nova/pkg/nova](https://github.com/NzrlAfndi/Nova/pkg/nova)"

func GET(c *nova.Context) {
	c.JSON(200, map[string]any{
		"users": []string{"Alice", "Bob"},
	})
}
```

Nova automatically detects the file during `dev`, `build`, or `make:api` and registers `/api/users` without manual route wiring in `main.go`.

### Context Helpers (`*nova.Context`)

- `c.JSON(status, data)` — Serialize data as UTF-8 JSON with the given HTTP status code.
- `c.Param(key)` — Retrieve dynamic path parameters (e.g., `[id]`).
- `c.Query(key)` — Retrieve URL query string parameters.
- `c.Bind(&dst)` — Decode a JSON request body into a Go struct or map.
- `c.Parallel(fn1, fn2, ...)` — Execute multiple independent tasks concurrently using goroutines.

## SEO & Metadata

Nova renders SEO tags directly into the HTML `<head>` on the server before serving the response to browsers and search engine crawlers.

### Static Page Metadata (TSX)

Export a `metadata` object inside any `page.tsx` file:

```tsx
export const metadata = {
  title: 'About | Nova App',
  description: 'Learn more about our full-stack Go and TSX architecture.',
};

export default function AboutPage() {
  return <h1>About</h1>;
}
```

### Dynamic Metadata from Controllers (Go)

Bind a resolver function via `app.PageMeta` to generate metadata dynamically from database queries or business logic:

```go
package main

import (
	"[github.com/NzrlAfndi/Nova/pkg/nova](https://github.com/NzrlAfndi/Nova/pkg/nova)"
)

func main() {
	app := nova.New()

	app.PageMeta("/products/{slug}", func(c *nova.Context) nova.Meta {
		slug := c.Param("slug")
		return nova.Meta{
			Title:       slug + " | Nova Store",
			Description: "Product details for " + slug,
			Canonical:   "[https://example.com/products/](https://example.com/products/)" + slug,
			OGType:      "product",
			OGImage:     "[https://example.com/public/preview.png](https://example.com/public/preview.png)",
		}
	})

	app.Run()
}
```

## Production Deployment

Build an optimized, stripped production binary:

```bash
go run . build
./dist/app
```

## License

MIT License — see [LICENSE](LICENSE) for details.