package nova

import (
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/NzrlAfndi/Nova/internal/compiler"
)

var dynamicSegRe = regexp.MustCompile(`\[([^\]]+)\]`)

type App struct {
	mux *http.ServeMux
}

func New() *App {
	return &App{mux: http.NewServeMux()}
}

func (a *App) Run() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "dev":
			a.runDev()
			return
		case "make:page":
			a.runMakePage(os.Args[2:])
			return
		}
	}

	fmt.Println("🚀 Nova Production Server berjalan di http://localhost:8080")
	_ = http.ListenAndServe(":8080", a.mux)
}

func (a *App) runDev() {
	appDir := "src/app"
	a.mux.Handle("GET /_nova/", http.StripPrefix("/_nova/", http.FileServer(http.Dir(".nova/dist"))))
	a.mux.Handle("GET /public/", http.StripPrefix("/public/", http.FileServer(http.Dir("public"))))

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

		outJS, err := compiler.BundlePage(path, bundleSubDir, false)
		if err != nil {
			return err
		}

		jsPublicURL := "/_nova/" + filepath.ToSlash(strings.TrimPrefix(outJS, ".nova/dist/"))
		fmt.Printf("  ➜ Route: %-18s (%s)\n", routeURL, path)

		// --- BAGIAN YANG DIPERBARUI ---
		pattern := "GET " + routeURL
		if routeURL == "/" {
			pattern = "GET /{$}"
		}

		a.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			html := fmt.Sprintf(`<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>Nova App</title>
</head>
<body>
  <div id="root"></div>
  <script type="importmap">
    {
      "imports": {
        "$nova/ui": "https://esm.sh/preact@10.24.3/hooks",
        "preact": "https://esm.sh/preact@10.24.3"
      }
    }
  </script>
  <script type="module">
    import { render, h } from '$nova/ui';
    import Page from '%s';
    render(h(Page, {}), document.getElementById('root'));
  </script>
</body>
</html>`, jsPublicURL)
			_, _ = w.Write([]byte(html))
		})
		// ------------------------------

		return nil
	})

	if err != nil {
		fmt.Println("Dev error:", err)
		os.Exit(1)
	}

	fmt.Println("\n⚡ Nova Dev Server aktif di http://localhost:8080")
	_ = http.ListenAndServe(":8080", a.mux)
}

func (a *App) runMakePage(args []string) {
	if len(args) == 0 {
		fmt.Println("Gunakan: go run . make:page <nama-route>")
		os.Exit(1)
	}
	routePath := strings.Trim(args[0], "/")
	targetDir := filepath.Join("src", "app", routePath)
	_ = os.MkdirAll(targetDir, 0755)

	pageFile := filepath.Join(targetDir, "page.tsx")
	content := fmt.Sprintf(`export default function Page() {
  return (
    <main style={{ padding: '2rem', fontFamily: 'system-ui, sans-serif' }}>
      <h1>Halaman /%s</h1>
    </main>
  );
}
`, routePath)
	_ = os.WriteFile(pageFile, []byte(content), 0644)
	fmt.Printf("✅ Halaman dibuat: %s\n", pageFile)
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
