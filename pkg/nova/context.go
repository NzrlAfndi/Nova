package nova

import (
	"encoding/json"
	"net/http"
	"sync"
)

type Context struct {
	W http.ResponseWriter
	R *http.Request
}

func (c *Context) JSON(status int, data any) {
	c.W.Header().Set("Content-Type", "application/json; charset=utf-8")
	c.W.WriteHeader(status)
	_ = json.NewEncoder(c.W).Encode(data)
}

func (c *Context) Param(key string) string {
	return c.R.PathValue(key)
}

func (c *Context) Query(key string) string {
	return c.R.URL.Query().Get(key)
}

func (c *Context) Bind(dst any) error {
	return json.NewDecoder(c.R.Body).Decode(dst)
}

// Parallel executes multiple functions concurrently using goroutines.
func (c *Context) Parallel(tasks ...func()) {
	var wg sync.WaitGroup
	wg.Add(len(tasks))
	for _, fn := range tasks {
		go func(f func()) {
			defer wg.Done()
			f()
		}(fn)
	}
	wg.Wait()
}