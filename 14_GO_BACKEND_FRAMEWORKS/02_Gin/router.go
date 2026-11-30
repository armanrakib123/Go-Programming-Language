package ginstyle

import (
	"encoding/json"
	"net/http"
)

// Context Gin-এর *gin.Context ধাঁচের রিকোয়েস্ট-রেসপন্স কন্টেইনার।
type Context struct {
	Writer   http.ResponseWriter
	Request  *http.Request
	handlers []HandlerFunc
	index    int
}

type HandlerFunc func(*Context)

func (c *Context) Next() {
	c.index++
	for c.index < len(c.handlers) {
		c.handlers[c.index](c)
		c.index++
	}
}

func (c *Context) JSON(code int, obj any) {
	c.Writer.Header().Set("Content-Type", "application/json")
	c.Writer.WriteHeader(code)
	_ = json.NewEncoder(c.Writer).Encode(obj)
}

type Engine struct {
	middlewares []HandlerFunc
	routes      map[string]HandlerFunc
}

func New() *Engine { return &Engine{routes: make(map[string]HandlerFunc)} }
func (e *Engine) Use(mw HandlerFunc) { e.middlewares = append(e.middlewares, mw) }
func (e *Engine) GET(path string, h HandlerFunc) { e.routes["GET "+path] = h }

func (e *Engine) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h, ok := e.routes[r.Method+" "+r.URL.Path]
	if !ok {
		http.NotFound(w, r)
		return
	}
	chain := append(append([]HandlerFunc{}, e.middlewares...), h)
	ctx := &Context{Writer: w, Request: r, handlers: chain, index: -1}
	ctx.Next()
}
