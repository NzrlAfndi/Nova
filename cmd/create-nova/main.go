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
		fmt.Print("Project name: ")
		reader := bufio.NewReader(os.Stdin)
		input, _ := reader.ReadString('\n')
		projectName = strings.TrimSpace(input)
	}

	if projectName == "" {
		projectName = "my-nova-app"
	}

	dirs := []string{
		"src/app/api/health",
		"src/app/api/home",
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

	modName := filepath.Base(projectName)

	files := map[string]string{
		"main.go":                        tplMainGo,
		"src/app/page.tsx":               tplPageTsx,
		"src/app/api/health/route.go":    tplHealthRoute,
		"src/app/api/home/route.go":      strings.ReplaceAll(tplHomeRoute, "nova-app", modName),
		"src/controllers/home.go":        tplHomeController,
		"src/components/StatusCard.tsx":  tplStatusCardComponent,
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

	run(projectName, "go", "mod", "init", modName)
	run(projectName, "go", "get", repoModule+"@latest")
	run(projectName, "go", "mod", "tidy")

	fmt.Printf("\nProject initialized! Get started:\n  cd %s\n  go run . dev\n", projectName)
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

const tplHealthRoute = `package health

import (
	"time"
	"` + repoModule + `/pkg/nova"
)

func GET(c *nova.Context) {
	c.JSON(200, map[string]any{
		"status":    "Online",
		"message":   "Go HTTP server is running and responding normally",
		"timestamp": time.Now().Format("15:04:05"),
	})
}
`

const tplHomeController = `package controllers

import "` + repoModule + `/pkg/nova"

type HomeController struct{}

func (ctrl *HomeController) Index(c *nova.Context) {
	c.JSON(200, map[string]any{
		"title":   "HomeController",
		"message": "Hello! This message was served directly from src/controllers/home.go",
	})
}
`

const tplHomeRoute = `package home

import (
	"nova-app/src/controllers"
	"` + repoModule + `/pkg/nova"
)

var homeCtrl = &controllers.HomeController{}

func GET(c *nova.Context) {
	homeCtrl.Index(c)
}
`

const tplStatusCardComponent = `interface StatusCardProps {
  label: string;
  endpoint: string;
  value: string;
  detail: string;
  icon: 'server' | 'controller';
}

export function StatusCard({ label, endpoint, value, detail, icon }: StatusCardProps) {
  return (
    <div
      style={{
        background: 'linear-gradient(180deg, rgba(255,255,255,0.06) 0%, rgba(255,255,255,0.015) 100%)',
        border: '1px solid rgba(255,255,255,0.1)',
        boxShadow: 'inset 0 1px 0 0 rgba(255,255,255,0.12), 0 10px 30px -10px rgba(0,0,0,0.8)',
        borderRadius: '14px',
        padding: '1.35rem',
        textAlign: 'left',
        backdropFilter: 'blur(12px)',
      }}
    >
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: '0.85rem' }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', color: '#a1a1aa', fontSize: '0.8rem', fontWeight: 500 }}>
          {icon === 'server' ? (
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="#38bdf8" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
              <rect x="2" y="2" width="20" height="8" rx="2" ry="2" />
              <rect x="2" y="14" width="20" height="8" rx="2" ry="2" />
              <line x1="6" y1="6" x2="6.01" y2="6" />
              <line x1="6" y1="18" x2="6.01" y2="18" />
            </svg>
          ) : (
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="#a78bfa" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
              <polyline points="16 18 22 12 16 6" />
              <polyline points="8 6 2 12 8 18" />
            </svg>
          )}
          <span>{label}</span>
        </div>

        <code style={{ fontSize: '0.72rem', color: '#71717a', background: 'rgba(255,255,255,0.04)', padding: '0.2rem 0.5rem', borderRadius: '6px', border: '1px solid rgba(255,255,255,0.06)' }}>
          {endpoint}
        </code>
      </div>

      <div style={{ fontSize: '1.05rem', fontWeight: 600, color: '#fafafa', marginBottom: '0.35rem' }}>
        {value}
      </div>

      <p style={{ fontSize: '0.84rem', color: '#a1a1aa', lineHeight: 1.5 }}>
        {detail}
      </p>
    </div>
  );
}
`

const tplPageTsx = `import { useState, useEffect } from '$nova/ui';
import { StatusCard } from '../components/StatusCard';

export const metadata = {
  title: 'Nova Framework — Full-Stack Go + TSX',
  description: 'A lightweight, zero-node_modules full-stack web framework powered by Go and TSX.',
};

export default function HomePage() {
  const [cursor, setCursor] = useState({ x: -1000, y: -1000 });
  const [health, setHealth] = useState({ status: 'Loading...', message: 'Connecting to /api/health', timestamp: '-' });
  const [controllerData, setControllerData] = useState({ title: 'Loading...', message: 'Connecting to /api/home' });

  useEffect(() => {
    fetch('/api/health')
      .then((res) => res.json())
      .then((data) => setHealth(data))
      .catch(() => setHealth({ status: 'Offline', message: 'Failed to connect to API', timestamp: '-' }));

    fetch('/api/home')
      .then((res) => res.json())
      .then((data) => setControllerData(data))
      .catch(() => setControllerData({ title: 'Error', message: 'Failed to load controller data' }));
  }, []);

  return (
    <div
      onMouseMove={(e: any) => setCursor({ x: e.clientX, y: e.clientY })}
      style={{
        position: 'relative',
        minHeight: '100vh',
        backgroundColor: '#030304',
        backgroundImage: 'radial-gradient(ellipse 80% 50% at 50% -15%, rgba(255, 255, 255, 0.08), transparent)',
        color: '#fafafa',
        overflow: 'hidden',
        display: 'flex',
        flexDirection: 'column',
        justifyContent: 'center',
        alignItems: 'center',
        padding: '3rem 1.5rem',
      }}
    >
      {/* Ambient base dot grid */}
      <div
        style={{
          position: 'fixed',
          inset: 0,
          pointerEvents: 'none',
          backgroundImage: 'radial-gradient(rgba(255, 255, 255, 0.09) 1px, transparent 1px)',
          backgroundSize: '24px 24px',
        }}
      />

      {/* Interactive cursor-following dot highlight */}
      <div
        style={{
          position: 'fixed',
          inset: 0,
          pointerEvents: 'none',
          backgroundImage: 'radial-gradient(rgba(255, 255, 255, 0.42) 1.25px, transparent 1.25px)',
          backgroundSize: '24px 24px',
          WebkitMaskImage: ` + "`radial-gradient(240px circle at ${cursor.x}px${cursor.y}px, black 0%, transparent 100%)`" + `,
          maskImage: ` + "`radial-gradient(240px circle at ${cursor.x}px${cursor.y}px, black 0%, transparent 100%)`" + `,
        }}
      />

      {/* Main Content */}
      <main style={{ position: 'relative', zIndex: 1, maxWidth: '780px', width: '100%' }}>
        <div style={{ textAlign: 'center', marginBottom: '2.75rem' }}>
          <h1
            style={{
              fontSize: '3.25rem',
              fontWeight: 800,
              letterSpacing: '-0.04em',
              background: 'linear-gradient(180deg, #ffffff 0%, #8e8e93 100%)',
              WebkitBackgroundClip: 'text',
              WebkitTextFillColor: 'transparent',
            }}
          >
            Nova Framework
          </h1>

          <p style={{ color: '#a1a1aa', fontSize: '1.05rem', marginTop: '0.85rem', lineHeight: 1.6 }}>
            Edit <code style={{ color: '#e4e4e7', background: 'rgba(255,255,255,0.06)', padding: '0.2rem 0.45rem', borderRadius: '6px', border: '1px solid rgba(255,255,255,0.08)' }}>src/app/page.tsx</code> to customize this view.
          </p>
        </div>

        {/* Live Data Examples from API Route & Controller */}
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(300px, 1fr))', gap: '1rem', marginBottom: '1.5rem' }}>
          <StatusCard
            icon="server"
            label="API Route"
            endpoint="GET /api/health"
            value={` + "`Status: ${health.status} (${health.timestamp})`" + `}
            detail={health.message}
          />

          <StatusCard
            icon="controller"
            label="Controller"
            endpoint="GET /api/home"
            value={controllerData.title}
            detail={controllerData.message}
          />
        </div>

        {/* CLI Workflow Quick Reference */}
        <div
          style={{
            background: 'linear-gradient(180deg, rgba(255,255,255,0.04) 0%, rgba(255,255,255,0.01) 100%)',
            border: '1px solid rgba(255,255,255,0.08)',
            boxShadow: 'inset 0 1px 0 0 rgba(255,255,255,0.08)',
            borderRadius: '14px',
            padding: '1.35rem',
          }}
        >
          <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', marginBottom: '0.9rem', fontSize: '0.85rem', fontWeight: 600, color: '#e4e4e7' }}>
            <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="#a1a1aa" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
              <polyline points="4 17 10 11 4 5" />
              <line x1="12" y1="19" x2="20" y2="19" />
            </svg>
            <span>CLI Generators</span>
          </div>

          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(210px, 1fr))', gap: '0.75rem', fontSize: '0.82rem' }}>
            <div style={{ background: 'rgba(0,0,0,0.45)', border: '1px solid rgba(255,255,255,0.06)', borderRadius: '8px', padding: '0.75rem' }}>
              <div style={{ color: '#71717a', marginBottom: '0.25rem' }}>Scaffold a new page</div>
              <code style={{ color: '#e4e4e7' }}>go run . make:page about</code>
            </div>
            <div style={{ background: 'rgba(0,0,0,0.45)', border: '1px solid rgba(255,255,255,0.06)', borderRadius: '8px', padding: '0.75rem' }}>
              <div style={{ color: '#71717a', marginBottom: '0.25rem' }}>Scaffold an API endpoint</div>
              <code style={{ color: '#e4e4e7' }}>go run . make:api users</code>
            </div>
            <div style={{ background: 'rgba(0,0,0,0.45)', border: '1px solid rgba(255,255,255,0.06)', borderRadius: '8px', padding: '0.75rem' }}>
              <div style={{ color: '#71717a', marginBottom: '0.25rem' }}>Scaffold a controller</div>
              <code style={{ color: '#e4e4e7' }}>go run . make:controller post</code>
            </div>
          </div>
        </div>
      </main>
    </div>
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
