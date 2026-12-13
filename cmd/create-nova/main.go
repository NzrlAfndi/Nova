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
		fmt.Print("Enter project name: ")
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
		"main.go":                      tplMainGo,
		"src/app/page.tsx":             tplPageTsx,
		"src/db/schema.prisma":         tplSchema,
		"tsconfig.json":                tplTsConfig,
		".gitignore":                   ".nova/\n.env\n*.db\n*.exe\n",
		".nova/runtime/index.js":       tplRuntimeJS,
		".nova/runtime/jsx-runtime.js": tplJsxRuntimeJS,
		".nova/runtime/index.d.ts":     tplRuntimeDts,
	}

	for path, content := range files {
		if err := os.WriteFile(filepath.Join(projectName, path), []byte(content), 0644); err != nil {
			panic(err)
		}
	}

	run(projectName, "go", "mod", "init", projectName)
	run(projectName, "go", "get", repoModule+"@latest")
	run(projectName, "go", "mod", "tidy")

	fmt.Printf("\n✅ Done! Run Project With Command:\n  cd %s\n  go run . dev\n", projectName)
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

const tplPageTsx = `import { useState } from '$nova/ui';

export default function HomePage() {
  const [count, setCount] = useState(0);

  return (
    <main style={{ padding: '2rem', fontFamily: 'system-ui, sans-serif' }}>
      <h1>Nova Framework</h1>
      <p>Edit <code>src/app/page.tsx</code> untuk mulai membangun aplikasi.</p>
      <button
        onClick={() => setCount(count + 1)}
        style={{ padding: '0.5rem 1rem', marginTop: '1rem', cursor: 'pointer' }}
      >
        Diklik {count} kali
      </button>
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
    "baseUrl": ".",
    "paths": {
      "$nova/ui": ["./.nova/runtime/index.d.ts"]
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
export namespace JSX {
  interface IntrinsicElements { [elem: string]: any; }
}
`
