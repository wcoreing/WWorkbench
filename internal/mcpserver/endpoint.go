package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"syscall"
	"time"
)

const readyWait = 25 * time.Second

// listenRetryBudget wails 热重启时旧进程可能尚未释放端口，短暂重试避免 early listen 失败。
const listenRetryBudget = 8 * time.Second

// Endpoint 提前占用 MCP 端口。工作台未就绪时挂起请求，就绪后交给正式 handler。
// 避免 Cursor 在启动窗口里遇到 ECONNREFUSED 后把服务标成失败。
type Endpoint struct {
	mu         sync.RWMutex
	listenAddr string
	baseURL    string
	srv        *http.Server
	handler    http.Handler
	authToken  string
}

// Listen 绑定地址并开始接受连接。此时还没有工具面，请求会等到 SetHandler。
// 端口占用时会在 listenRetryBudget 内重试（适配 wails 热重启竞态）。
func Listen(addr string) (*Endpoint, error) {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		addr = DefaultHTTPAddr
	}
	deadline := time.Now().Add(listenRetryBudget)
	for {
		ep, err := listenOnce(addr)
		if err == nil {
			return ep, nil
		}
		if !isAddrInUse(err) || time.Now().After(deadline) {
			return nil, err
		}
		log.Printf("mcp: listen %s busy, retrying… (%v)", addr, err)
		time.Sleep(200 * time.Millisecond)
	}
}

func listenOnce(addr string) (*Endpoint, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("mcp listen %s: %w", addr, err)
	}
	host, port, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		_ = ln.Close()
		return nil, err
	}
	ep := &Endpoint{
		listenAddr: net.JoinHostPort(host, port),
		baseURL:    fmt.Sprintf("http://%s:%s", host, port),
	}
	ep.srv = &http.Server{Handler: http.HandlerFunc(ep.serve)}
	go func() {
		if err := ep.srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Printf("mcp: serve %s: %v", ep.listenAddr, err)
		}
	}()
	log.Printf("mcp: listening %s", ep.baseURL)
	return ep, nil
}

func isAddrInUse(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, syscall.EADDRINUSE) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "address already in use") || strings.Contains(msg, "bind: address already in use")
}

// SetHandler 装上正式 MCP handler。已连上、还在等待的请求会继续处理。
func (e *Endpoint) SetHandler(h http.Handler) {
	if e == nil {
		return
	}
	e.mu.Lock()
	e.handler = h
	e.mu.Unlock()
}

// SetAuthToken 设置 Bearer token（空则不鉴权；生产由 Store 保证非空）。
func (e *Endpoint) SetAuthToken(token string) {
	if e == nil {
		return
	}
	e.mu.Lock()
	e.authToken = strings.TrimSpace(token)
	e.mu.Unlock()
}

// AuthToken 当前鉴权 token。
func (e *Endpoint) AuthToken() string {
	if e == nil {
		return ""
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.authToken
}

// ListenAddr 实际绑定地址。
func (e *Endpoint) ListenAddr() string {
	if e == nil {
		return ""
	}
	return e.listenAddr
}

// EndpointURL 核工具面 URL。
func (e *Endpoint) EndpointURL() string {
	if e == nil {
		return ""
	}
	return e.baseURL + "/mcp"
}

// WorkbenchEndpointURL 产品工具面 URL。
func (e *Endpoint) WorkbenchEndpointURL() string {
	if e == nil {
		return ""
	}
	return e.baseURL + "/mcp/workbench"
}

// HealthURL 健康检查 URL。
func (e *Endpoint) HealthURL() string {
	if e == nil {
		return ""
	}
	return e.baseURL + "/health"
}

// CursorQueueURL Web 入队壳（需 ?token= 或 Bearer）。
func (e *Endpoint) CursorQueueURL() string {
	if e == nil {
		return ""
	}
	return e.baseURL + "/cursor-queue"
}

// Stop 关闭监听。优先优雅 Shutdown；超时或失败后 Close，保证端口立刻可被热重启占用。
func (e *Endpoint) Stop(ctx context.Context) error {
	if e == nil || e.srv == nil {
		return nil
	}
	if ctx == nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(context.Background(), 500*time.Millisecond)
		defer cancel()
	}
	err := e.srv.Shutdown(ctx)
	_ = e.srv.Close()
	return err
}

func (e *Endpoint) current() http.Handler {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.handler
}

func (e *Endpoint) token() string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.authToken
}

func (e *Endpoint) serve(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		writeRestrictedCORS(w, r)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	path := r.URL.Path
	isHealth := path == "/health" || path == "/health/"
	if !isHealth && !authorizeRequest(r, e.token()) {
		writeUnauthorized(w, r)
		return
	}
	if h := e.current(); h != nil {
		h.ServeHTTP(w, r)
		return
	}
	if isHealth {
		writeRestrictedCORS(w, r)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"ready":false,"name":"wworkbench"}`))
		return
	}
	h := e.waitHandler(r.Context())
	if h == nil {
		writeRestrictedCORS(w, r)
		w.Header().Set("Retry-After", "1")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"ok":false,"error":"workbench starting"}`))
		return
	}
	h.ServeHTTP(w, r)
}

// waitHandler 等到正式 handler，或请求取消，或超过 readyWait。
func (e *Endpoint) waitHandler(ctx context.Context) http.Handler {
	deadline := time.NewTimer(readyWait)
	defer deadline.Stop()
	tick := time.NewTicker(150 * time.Millisecond)
	defer tick.Stop()
	for {
		if h := e.current(); h != nil {
			return h
		}
		select {
		case <-ctx.Done():
			return nil
		case <-deadline.C:
			return e.current()
		case <-tick.C:
		}
	}
}

