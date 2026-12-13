package compiler

import (
	"fmt"
	"path/filepath"

	"github.com/evanw/esbuild/pkg/api"
)

func BundlePage(entryFile string, outDir string, isProd bool) (string, error) {
	result := api.Build(api.BuildOptions{
		EntryPoints:       []string{entryFile},
		Bundle:            true,
		Outdir:            outDir,
		Write:             true,
		Format:            api.FormatESModule,
		Target:            api.ES2020,
		JSX:               api.JSXAutomatic,
		JSXImportSource:   "$nova/ui",
		MinifyWhitespace:  isProd,
		MinifyIdentifiers: isProd,
		MinifySyntax:      isProd,
		Sourcemap:         api.SourceMapInline,
		Alias: map[string]string{
			"$nova/ui":             "./.nova/runtime/index.js",
			"$nova/ui/jsx-runtime": "./.nova/runtime/jsx-runtime.js",
		},
	})

	if len(result.Errors) > 0 {
		return "", fmt.Errorf("esbuild error pada %s: %s", entryFile, result.Errors[0].Text)
	}

	baseName := filepath.Base(entryFile)
	jsName := baseName[:len(baseName)-len(filepath.Ext(baseName))] + ".js"
	return filepath.Join(outDir, jsName), nil
}