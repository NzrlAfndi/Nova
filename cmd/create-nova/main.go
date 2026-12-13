package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const repoModule = "github.com/NzrlAfndi/Nova"

func main() {
	var projectName string

	if len(os.Args) > 1 {
		projectName = strings.TrimSpace(os.Args[1])
	} else {
		fmt.Print("✔ Nama proyek: ")
		reader := bufio.NewReader(os.Stdin)
		input, _ := reader.ReadString('\n')
		projectName = strings.TrimSpace(input)
	}

	if projectName == "" {
		projectName = "my-nova-app"
	}

	dirs := []string{
		"src/app/api/health",
		"src/components",
		"src/controllers",
		"src/db",
		"public",
		".nova/runtime",
		".nova/dist",
	}

	for _, d := range dirs {
		if err := os.MkdirAll(filepath.Join(projectName, d), 0755); err != nil {
			panic(err)
		}
	}

	files := map[string]string{
		"main.go":                        tplMainGo,
		"src/app/page.tsx":               tplPageTsx,
		"src/app/api/health/route.go":    tplHealthRoute,
		"src/controllers/home.go":        tplHomeController,
		"src/db/schema.prisma":           tplSchema,
		"tsconfig.json":                  tplTsConfig,
		".gitignore":                     ".nova/\nnova_routes_gen.go\n.env\n*.db\n*.exe\n",
		".nova/runtime/index.js":         tplRuntimeJS,
		".nova/runtime/jsx-runtime.js":   tplJsxRuntimeJS,
		".nova/runtime/index.d.ts":       tplRuntimeDts,
		".nova/runtime/jsx-runtime.d.ts": tplJsxRuntimeDts,
	}

	for path, content := range files {
		if err := os.WriteFile(filepath.Join(projectName, path), []byte(content), 0644); err != nil {
			panic(err)
		}
	}

	run(projectName, "go", "mod", "init", filepath.Base(projectName))
	run(projectName, "go", "get", repoModule+"@latest")
	run(projectName, "go", "mod", "tidy")

	fmt.Printf("\n✅ Selesai! Jalankan:\n  cd %s\n  go run . dev\n", projectName)
}

func run(dir, name string, args ...string) {
	c := exec.Command(name, args...)
	c.Dir = dir
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	_ = c.Run()
}

const tplMainGo = `package main

import "` + repoModule + `/pkg/nova"

func main() {
	app := nova.New()
	app.Run()
}
`

const tplPageTsx = `import { useState, useEffect } from '$nova/ui';

export default function HomePage() {
  const [count, setCount] = useState(0);
  const [apiStatus, setApiStatus] = useState('Memeriksa...');

  useEffect(() => {
    fetch('/api/health')
      .then((res) => res.json())
      .then((data) => setApiStatus(data.status === 'ok' ? 'Online (Go Server)' : 'Offline'))
      .catch(() => setApiStatus('Offline'));
  }, []);

  const cardStyle = {
    background: '#18181b',
    border: '1px solid #27272a',
    borderRadius: '12px',
    padding: '1.25rem',
    textAlign: 'left' as const,
  };

  return (
    <main style={{ minHeight: '100vh', display: 'flex', flexDirection: 'column', justifyContent: 'center', alignItems: 'center', padding: '2rem' }}>
      <div style={{ maxWidth: '720px', width: '100%', textAlign: 'center' }}>
        <span style={{ display: 'inline-block', padding: '0.35rem 0.85rem', borderRadius: '999px', background: '#18181b', border: '1px solid #27272a', fontSize: '0.8rem', color: '#38bdf8', marginBottom: '1.5rem' }}>
          ⚡ Zero-Node_Modules Full-Stack Go + TSX
        </span>

        <h1 style={{ fontSize: '3.25rem', fontWeight: 800, letterSpacing: '-0.03em', background: 'linear-gradient(to right, #ffffff, #a1a1aa)', WebkitBackgroundClip: 'text', WebkitTextFillColor: 'transparent' }}>
          Selamat Datang di Nova
        </h1>

        <p style={{ color: '#a1a1aa', fontSize: '1.1rem', marginTop: '1rem', lineHeight: 1.6 }}>
          Edit <code style={{ color: '#e4e4e7', background: '#27272a', padding: '0.2rem 0.45rem', borderRadius: '6px' }}>src/app/page.tsx</code> dan simpan — browser akan otomatis me-reload perubahanmu.
        </p>

        <div style={{ display: 'flex', gap: '1rem', justifyContent: 'center', alignItems: 'center', marginTop: '2rem', flexWrap: 'wrap' }}>
          <button
            onClick={() => setCount(count + 1)}
            style={{ background: '#fafafa', color: '#09090b', border: 'none', padding: '0.75rem 1.5rem', borderRadius: '8px', fontWeight: 600, cursor: 'pointer', fontSize: '0.95rem' }}
          >
            Interactive Counter: {count}
          </button>

          <div style={{ padding: '0.75rem 1.25rem', borderRadius: '8px', background: '#18181b', border: '1px solid #27272a', fontSize: '0.9rem', color: '#a1a1aa' }}>
            Backend API: <strong style={{ color: '#4ade80' }}>{apiStatus}</strong>
          </div>
        </div>

        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(200px, 1fr))', gap: '1rem', marginTop: '3rem' }}>
          <div style={cardStyle}>
            <h3 style={{ fontSize: '1rem', fontWeight: 600, marginBottom: '0.4rem' }}>📄 Buat Halaman</h3>
            <code style={{ fontSize: '0.8rem', color: '#38bdf8' }}>go run . make:page about</code>
          </div>
          <div style={cardStyle}>
            <h3 style={{ fontSize: '1rem', fontWeight: 600, marginBottom: '0.4rem' }}>🔌 Buat API Route</h3>
            <code style={{ fontSize: '0.8rem', color: '#38bdf8' }}>go run . make:api users</code>
          </div>
          <div style={cardStyle}>
            <h3 style={{ fontSize: '1rem', fontWeight: 600, marginBottom: '0.4rem' }}>📦 Build Production</h3>
            <code style={{ fontSize: '0.8rem', color: '#38bdf8' }}>go run . build</code>
          </div>
        </div>
      </div>
    </main>
  );
}
`

const tplSchema = `datasource db {
  provider = "sqlite"
  url      = env("DATABASE_URL")
}
`

const tplTsConfig = `{
  "compilerOptions": {
    "target": "ES2022",
    "module": "ESNext",
    "jsx": "react-jsx",
    "jsxImportSource": "$nova/ui",
    "strict": true,
    "paths": {
      "$nova/ui": ["./.nova/runtime/index.d.ts"],
      "$nova/ui/jsx-runtime": ["./.nova/runtime/jsx-runtime.d.ts"]
    }
  }
}
`

const tplRuntimeJS = `export { useState, useEffect, useRef } from 'https://esm.sh/preact@10.24.3/hooks';
export { render, h } from 'https://esm.sh/preact@10.24.3';
`

const tplJsxRuntimeJS = `export { jsx, jsxs, Fragment } from 'https://esm.sh/preact@10.24.3/jsx-runtime';
`

const tplRuntimeDts = `export function useState<T>(v: T | (() => T)): [T, (val: T | ((prev: T) => T)) => void];
export function useEffect(fn: () => void | (() => void), deps?: any[]): void;
export function useRef<T>(initialValue: T): { current: T };
export namespace JSX {
  interface IntrinsicElements { [elem: string]: any; }
}
`

const tplJsxRuntimeDts = `export function jsx(type: any, props: any, key?: any): any;
export function jsxs(type: any, props: any, key?: any): any;
export const Fragment: any;

export namespace JSX {
  interface IntrinsicElements {
    [elemName: string]: any;
  }
}
`

const tplHealthRoute = `package health

import (
	"time"
	"` + repoModule + `/pkg/nova"
)

func GET(c *nova.Context) {
	c.JSON(200, map[string]any{
		"status":    "ok",
		"framework": "Nova",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}
`

const tplHomeController = `package controllers

import "` + repoModule + `/pkg/nova"

type HomeController struct{}

func (ctrl *HomeController) Index(c *nova.Context) {
	c.JSON(200, map[string]any{
		"message": "Halo dari HomeController!",
	})
}
`
