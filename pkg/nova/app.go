package nova

import (
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/NzrlAfndi/Nova/internal/compiler"
)

var (
	dynamicSegRe   = regexp.MustCompile(`\[([^\]]+)\]`)
	metaTitleRe    = regexp.MustCompile(`(?s)export\s+const\s+metadata\s*=\s*\{.*?title\s*:\s*['"` + "`" + `]([^'"` + "`" + `]+)['"` + "`" + `]`)
	metaDescRe     = regexp.MustCompile(`(?s)export\s+const\s+metadata\s*=\s*\{.*?description\s*:\s*['"` + "`" + `]([^'"` + "`" + `]+)['"` + "`" + `]`)
	routeCallbacks []func(*App)
)

func RegisterGeneratedRoutes(fn func(*App)) {
	routeCallbacks = append(routeCallbacks, fn)
}

type HandlerFunc func(c *Context)

type App struct {
	mux          *http.ServeMux
	metaHandlers map[string]MetaFunc
	lastBuildAt  int64
	mu           sync.RWMutex
}

func New() *App {
	app := &App{
		mux:          http.NewServeMux(),
		metaHandlers: make(map[string]MetaFunc),
		lastBuildAt:  time.Now().UnixMilli(),
	}
	for _, cb := range routeCallbacks {
		cb(app)
	}
	return app
}

func (a *App) PageMeta(routePattern string, fn MetaFunc) {
	a.metaHandlers[routePattern] = fn
}

func (a *App) GET(path string, h HandlerFunc)     { a.handle("GET", path, h) }
func (a *App) POST(path string, h HandlerFunc)    { a.handle("POST", path, h) }
func (a *App) PUT(path string, h HandlerFunc)     { a.handle("PUT", path, h) }
func (a *App) PATCH(path string, h HandlerFunc)   { a.handle("PATCH", path, h) }
func (a *App) DELETE(path string, h HandlerFunc)  { a.handle("DELETE", path, h) }
func (a *App) OPTIONS(path string, h HandlerFunc) { a.handle("OPTIONS", path, h) }
func (a *App) HEAD(path string, h HandlerFunc)    { a.handle("HEAD", path, h) }

func (a *App) handle(method, path string, h HandlerFunc) {
	pattern := method + " " + path
	if path == "/" {
		pattern = method + " /{$}"
	}
	a.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		h(&Context{W: w, R: r})
	})
}

func (a *App) Run() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "dev":
			a.runDev()
			return
		case "build":
			a.runBuild()
			return
		case "make:page":
			a.runMakePage(os.Args[2:])
			return
		case "make:api":
			a.runMakeAPI(os.Args[2:])
			return
		case "make:controller":
			a.runMakeController(os.Args[2:])
			return
		case "db:push":
			a.runDBPush()
			return
		case "help", "--help", "-h":
			a.printHelp()
			return
		}
	}

	if len(routeCallbacks) == 0 {
		a.registerDefaultHealth()
	}
	a.registerPages(true)
	fmt.Println("Nova production server listening on http://localhost:8080")
	_ = http.ListenAndServe(":8080", a.mux)
}

func (a *App) registerDefaultHealth() {
	a.GET("/api/health", func(c *Context) {
		c.JSON(200, map[string]any{
			"status":    "Online",
			"framework": "Nova",
			"timestamp": time.Now().Format(time.RFC3339),
		})
	})
}

func (a *App) runDev() {
	changed, err := GenerateRoutes()
	if err != nil {
		fmt.Println("Route codegen error:", err)
		os.Exit(1)
	}
	if changed && os.Getenv("NOVA_RELOADED") != "1" {
		cmd := exec.Command("go", "run", ".", "dev")
		cmd.Env = append(os.Environ(), "NOVA_RELOADED=1")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = os.Stdin
		_ = cmd.Run()
		return
	}

	if len(routeCallbacks) == 0 {
		a.registerDefaultHealth()
	}

	a.mux.HandleFunc("GET /_nova_hmr", func(w http.ResponseWriter, r *http.Request) {
		a.mu.RLock()
		ts := a.lastBuildAt
		a.mu.RUnlock()
		w.Header().Set("Content-Type", "text/plain")
		_, _ = fmt.Fprintf(w, "%d", ts)
	})

	a.registerPages(false)
	go a.watchFiles("src", "src/app")

	a.printRegisteredAPIs()
	fmt.Println("\nNova dev server running at http://localhost:8080")
	_ = http.ListenAndServe(":8080", a.mux)
}

func (a *App) registerPages(isProd bool) {
	a.mux.Handle("GET /_nova/", http.StripPrefix("/_nova/", http.FileServer(http.Dir(".nova/dist"))))
	a.mux.Handle("GET /public/", http.StripPrefix("/public/", http.FileServer(http.Dir("public"))))

	pages, err := a.compileAllPages("src/app", isProd)
	if err != nil {
		fmt.Println("Compile error:", err)
		os.Exit(1)
	}

	for routeURL, info := range pages {
		rURL := routeURL
		page := info
		if !isProd {
			fmt.Printf("  -> Page : %-20s (%s)\n", rURL, page.srcPath)
		}

		pattern := "GET " + rURL
		if rURL == "/" {
			pattern = "GET /{$}"
		}

		a.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			meta := page.staticMeta
			if metaFn, exists := a.metaHandlers[rURL]; exists {
				meta = metaFn(&Context{W: w, R: r})
			}

			hmrScript := ""
			if !isProd {
				hmrScript = `
    let lastTs = null;
    setInterval(async () => {
      try {
        const res = await fetch('/_nova_hmr');
        const ts = await res.text();
        if (lastTs && lastTs !== ts) location.reload();
        lastTs = ts;
      } catch (_) {}
    }, 1000);`
			}

			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			html := fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  %s
  <style>
    *, *::before, *::after { box-sizing: border-box; margin: 0; padding: 0; }
    body { background: #030304; color: #fafafa; font-family: system-ui, -apple-system, sans-serif; }
  </style>
</head>
<body>
  <div id="root"></div>
  <script type="importmap">
    {
      "imports": {
        "$nova/ui": "https://esm.sh/preact@10.24.3/hooks",
        "$nova/ui/jsx-runtime": "https://esm.sh/preact@10.24.3/jsx-runtime",
        "preact": "https://esm.sh/preact@10.24.3"
      }
    }
  </script>
  <script type="module">
    import { render, h } from 'preact';
    import Page from '%s';
    render(h(Page, {}), document.getElementById('root'));%s
  </script>
</body>
</html>`, meta.renderHTML(), page.jsPublicURL, hmrScript)
			_, _ = w.Write([]byte(html))
		})
	}
}

func (a *App) printRegisteredAPIs() {
	_ = filepath.WalkDir("src/app/api", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() != "route.go" {
			return nil
		}
		rel, _ := filepath.Rel("src/app/api", filepath.Dir(path))
		url := "/api"
		if rel != "." {
			url = dirToRouteURL(filepath.Join("api", rel))
		}
		fmt.Printf("  -> API  : %-20s (%s)\n", url, path)
		return nil
	})
}

type pageInfo struct {
	srcPath     string
	jsPublicURL string
	staticMeta  Meta
}

func (a *App) compileAllPages(appDir string, isProd bool) (map[string]pageInfo, error) {
	pages := make(map[string]pageInfo)
	err := filepath.WalkDir(appDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if d.Name() != "page.tsx" && d.Name() != "page.jsx" {
			return nil
		}

		relDir, _ := filepath.Rel(appDir, filepath.Dir(path))
		routeURL := dirToRouteURL(relDir)
		bundleSubDir := filepath.Join(".nova/dist", relDir)

		outJS, err := compiler.BundlePage(path, bundleSubDir, isProd)
		if err != nil {
			return err
		}

		jsPublicURL := "/_nova/" + filepath.ToSlash(strings.TrimPrefix(outJS, ".nova/dist/"))
		pages[routeURL] = pageInfo{
			srcPath:     path,
			jsPublicURL: jsPublicURL,
			staticMeta:  extractStaticMeta(path),
		}
		return nil
	})
	return pages, err
}

func extractStaticMeta(tsxPath string) Meta {
	raw, err := os.ReadFile(tsxPath)
	if err != nil {
		return Meta{}
	}
	src := string(raw)
	var m Meta
	if match := metaTitleRe.FindStringSubmatch(src); len(match) > 1 {
		m.Title = match[1]
	}
	if match := metaDescRe.FindStringSubmatch(src); len(match) > 1 {
		m.Description = match[1]
	}
	return m
}

func (a *App) watchFiles(watchRoot, appDir string) {
	lastMod := scanLatestModTime(watchRoot)
	for {
		time.Sleep(700 * time.Millisecond)
		curMod := scanLatestModTime(watchRoot)
		if curMod > lastMod {
			lastMod = curMod
			if _, err := GenerateRoutes(); err != nil {
				fmt.Println("Route sync error:", err)
			}
			if _, err := a.compileAllPages(appDir, false); err != nil {
				fmt.Println("Rebuild error:", err)
			} else {
				a.mu.Lock()
				a.lastBuildAt = time.Now().UnixMilli()
				a.mu.Unlock()
				fmt.Println("Change detected - TSX bundles rebuilt")
			}
		}
	}
}

func scanLatestModTime(root string) int64 {
	var latest int64
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, err := d.Info(); err == nil {
			if t := info.ModTime().UnixMilli(); t > latest {
				latest = t
			}
		}
		return nil
	})
	return latest
}

func (a *App) runBuild() {
	fmt.Println("Synchronizing API routes...")
	if _, err := GenerateRoutes(); err != nil {
		fmt.Println("Route codegen failed:", err)
		os.Exit(1)
	}
	fmt.Println("Building production TSX assets...")
	if _, err := a.compileAllPages("src/app", true); err != nil {
		fmt.Println("Build failed:", err)
		os.Exit(1)
	}
	_ = os.MkdirAll("dist", 0755)
	cmd := exec.Command("go", "build", "-ldflags=-s -w", "-o", "dist/app", ".")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Println("Failed to compile Go binary:", err)
		os.Exit(1)
	}
	fmt.Println("Build complete! Production binary ready at ./dist/app")
}

func (a *App) runMakePage(args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: go run . make:page <route-name>")
		os.Exit(1)
	}
	routePath := strings.Trim(args[0], "/")
	targetDir := filepath.Join("src", "app", routePath)
	_ = os.MkdirAll(targetDir, 0755)

	pageFile := filepath.Join(targetDir, "page.tsx")
	content := fmt.Sprintf(`export const metadata = {
  title: '%s | Nova App',
  description: 'Page generated by Nova Framework',
};

export default function Page() {
  return (
    <main style={{ maxWidth: '720px', margin: '4rem auto', padding: '0 1.5rem' }}>
      <h1 style={{ fontSize: '2rem', fontWeight: 700 }}>/%s</h1>
      <p style={{ color: '#a1a1aa', marginTop: '0.5rem' }}>
        Edit <code>src/app/%s/page.tsx</code> to customize this page.
      </p>
    </main>
  );
}
`, routePath, routePath, routePath)
	_ = os.WriteFile(pageFile, []byte(content), 0644)
	fmt.Printf("Created page: %s\n", pageFile)
}

func (a *App) runMakeAPI(args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: go run . make:api <endpoint-name>")
		os.Exit(1)
	}
	routePath := strings.Trim(args[0], "/")
	targetDir := filepath.Join("src", "app", "api", routePath)
	_ = os.MkdirAll(targetDir, 0755)

	apiFile := filepath.Join(targetDir, "route.go")
	pkgName := strings.ReplaceAll(filepath.Base(targetDir), "-", "_")
	pkgName = strings.Trim(pkgName, "[]")
	if pkgName == "" {
		pkgName = "api"
	}

	content := fmt.Sprintf(`package %s

import "github.com/NzrlAfndi/Nova/pkg/nova"

func GET(c *nova.Context) {
	c.JSON(200, map[string]any{
		"endpoint": "/api/%s",
		"message":  "Response from Nova API",
	})
}
`, pkgName, routePath)
	_ = os.WriteFile(apiFile, []byte(content), 0644)
	_, _ = GenerateRoutes()
	fmt.Printf("Created and registered API route: %s -> /api/%s\n", apiFile, routePath)
}

func (a *App) runMakeController(args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: go run . make:controller <ControllerName>")
		os.Exit(1)
	}
	name := strings.TrimSuffix(args[0], ".go")
	fileName := strings.ToLower(name) + ".go"
	targetFile := filepath.Join("src", "controllers", fileName)
	_ = os.MkdirAll("src/controllers", 0755)

	titleName := strings.ToUpper(name[:1]) + name[1:]
	content := fmt.Sprintf(`package controllers

import "github.com/NzrlAfndi/Nova/pkg/nova"

type %sController struct{}

func (ctrl *%sController) Index(c *nova.Context) {
	c.JSON(200, map[string]any{
		"controller": "%s",
		"status":     "ready",
	})
}
`, titleName, titleName, titleName)
	_ = os.WriteFile(targetFile, []byte(content), 0644)
	fmt.Printf("Created controller: %s\n", targetFile)
}

func (a *App) runDBPush() {
	schemaPath := "src/db/schema.prisma"
	if _, err := os.Stat(schemaPath); os.IsNotExist(err) {
		fmt.Println("Error: src/db/schema.prisma not found.")
		os.Exit(1)
	}
	fmt.Println("Synchronizing database schema from", schemaPath)
	cmd := exec.Command("go", "run", "github.com/steebchen/prisma-client-go", "db", "push", "--schema="+schemaPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Println("Ensure prisma-client-go is installed in go.mod:", err)
	}
}

func (a *App) printHelp() {
	fmt.Println(`Nova Framework CLI

Available commands:
  go run . dev                     Start development server with TSX live rebuild
  go run . build                   Compile TSX assets and build production binary
  go run . make:page <route>       Create a new page at src/app/<route>/page.tsx
  go run . make:api <route>        Create an API endpoint at src/app/api/<route>/route.go
  go run . make:controller <name>  Create a controller at src/controllers/<name>.go
  go run . db:push                 Synchronize Prisma database schema`)
}

func dirToRouteURL(relDir string) string {
	if relDir == "." {
		return "/"
	}
	parts := strings.Split(filepath.ToSlash(relDir), "/")
	var clean []string
	for _, p := range parts {
		if strings.HasPrefix(p, "(") && strings.HasSuffix(p, ")") {
			continue
		}
		p = dynamicSegRe.ReplaceAllString(p, "{$1}")
		clean = append(clean, p)
	}
	return "/" + strings.Join(clean, "/")
}
