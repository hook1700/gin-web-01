package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"gin-web-01/pkg/logger"
)

// 默认配置
const (
	defaultTimeout    = 10 * time.Second
	defaultMaxRetries = 0
)

// Client HTTP 客户端封装
type Client struct {
	httpClient *http.Client
	baseURL    string
	headers    map[string]string
	maxRetries int
}

// Option 客户端配置选项
type Option func(*Client)

// Response HTTP 响应封装
type Response struct {
	StatusCode int
	Headers    http.Header
	Body       []byte
}

// 全局默认客户端
var DefaultClient *Client

// Init 初始化全局默认客户端
func Init(opts ...Option) {
	DefaultClient = NewClient(opts...)
}

// NewClient 创建新的 HTTP 客户端
func NewClient(opts ...Option) *Client {
	c := &Client{
		httpClient: &http.Client{
			Timeout: defaultTimeout,
		},
		headers:    make(map[string]string),
		maxRetries: defaultMaxRetries,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// WithTimeout 设置请求超时时间
func WithTimeout(timeout time.Duration) Option {
	return func(c *Client) {
		c.httpClient.Timeout = timeout
	}
}

// WithBaseURL 设置基础 URL
func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		c.baseURL = baseURL
	}
}

// WithHeader 设置默认请求头
func WithHeader(key, value string) Option {
	return func(c *Client) {
		c.headers[key] = value
	}
}

// WithHeaders 批量设置默认请求头
func WithHeaders(headers map[string]string) Option {
	return func(c *Client) {
		for k, v := range headers {
			c.headers[k] = v
		}
	}
}

// WithMaxRetries 设置最大重试次数
func WithMaxRetries(maxRetries int) Option {
	return func(c *Client) {
		c.maxRetries = maxRetries
	}
}

// WithTransport 设置自定义 Transport
func WithTransport(transport http.RoundTripper) Option {
	return func(c *Client) {
		c.httpClient.Transport = transport
	}
}

// buildURL 拼接完整 URL
func (c *Client) buildURL(path string) string {
	if c.baseURL == "" {
		return path
	}
	return c.baseURL + path
}

// do 执行 HTTP 请求（支持重试）
func (c *Client) do(req *http.Request) (*Response, error) {
	// 设置默认请求头
	for k, v := range c.headers {
		if req.Header.Get(k) == "" {
			req.Header.Set(k, v)
		}
	}

	var resp *http.Response
	var err error
	attempts := c.maxRetries + 1

	for i := 0; i < attempts; i++ {
		if i > 0 {
			logger.Info(fmt.Sprintf("HTTP 请求重试第 %d 次: %s %s", i, req.Method, req.URL))
			time.Sleep(time.Duration(i) * 500 * time.Millisecond)

			// 重试时需要重新设置 Body
			if req.GetBody != nil {
				req.Body, err = req.GetBody()
				if err != nil {
					return nil, fmt.Errorf("重置请求体失败: %w", err)
				}
			}
		}

		resp, err = c.httpClient.Do(req)
		if err == nil && resp.StatusCode < 500 {
			break
		}
		if resp != nil {
			resp.Body.Close()
		}
	}

	if err != nil {
		return nil, fmt.Errorf("HTTP 请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应体失败: %w", err)
	}

	return &Response{
		StatusCode: resp.StatusCode,
		Headers:    resp.Header,
		Body:       body,
	}, nil
}

// Get 发送 GET 请求
func (c *Client) Get(ctx context.Context, url string, headers ...map[string]string) (*Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.buildURL(url), nil)
	if err != nil {
		return nil, fmt.Errorf("创建 GET 请求失败: %w", err)
	}
	applyHeaders(req, headers...)
	return c.do(req)
}

// Post 发送 POST 请求（JSON Body）
func (c *Client) Post(ctx context.Context, url string, body interface{}, headers ...map[string]string) (*Response, error) {
	return c.doWithBody(ctx, http.MethodPost, url, body, headers...)
}

// Put 发送 PUT 请求（JSON Body）
func (c *Client) Put(ctx context.Context, url string, body interface{}, headers ...map[string]string) (*Response, error) {
	return c.doWithBody(ctx, http.MethodPut, url, body, headers...)
}

// Patch 发送 PATCH 请求（JSON Body）
func (c *Client) Patch(ctx context.Context, url string, body interface{}, headers ...map[string]string) (*Response, error) {
	return c.doWithBody(ctx, http.MethodPatch, url, body, headers...)
}

// Delete 发送 DELETE 请求
func (c *Client) Delete(ctx context.Context, url string, headers ...map[string]string) (*Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, c.buildURL(url), nil)
	if err != nil {
		return nil, fmt.Errorf("创建 DELETE 请求失败: %w", err)
	}
	applyHeaders(req, headers...)
	return c.do(req)
}

// PostForm 发送 POST 表单请求
func (c *Client) PostForm(ctx context.Context, url string, formData string, headers ...map[string]string) (*Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.buildURL(url), bytes.NewBufferString(formData))
	if err != nil {
		return nil, fmt.Errorf("创建 POST Form 请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	applyHeaders(req, headers...)
	return c.do(req)
}

// doWithBody 发送带 JSON Body 的请求
func (c *Client) doWithBody(ctx context.Context, method, url string, body interface{}, headers ...map[string]string) (*Response, error) {
	var bodyReader io.Reader
	var bodyBytes []byte

	if body != nil {
		var err error
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("序列化请求体失败: %w", err)
		}
		bodyReader = bytes.NewReader(bodyBytes)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.buildURL(url), bodyReader)
	if err != nil {
		return nil, fmt.Errorf("创建 %s 请求失败: %w", method, err)
	}
	req.Header.Set("Content-Type", "application/json")

	// 支持重试时重新读取 Body
	if bodyBytes != nil {
		req.GetBody = func() (io.ReadCloser, error) {
			return io.NopCloser(bytes.NewReader(bodyBytes)), nil
		}
	}

	applyHeaders(req, headers...)
	return c.do(req)
}

// applyHeaders 应用额外的请求头
func applyHeaders(req *http.Request, headers ...map[string]string) {
	for _, h := range headers {
		for k, v := range h {
			req.Header.Set(k, v)
		}
	}
}

// BindJSON 将响应体解析为 JSON 对象
func (r *Response) BindJSON(v interface{}) error {
	if err := json.Unmarshal(r.Body, v); err != nil {
		return fmt.Errorf("解析响应 JSON 失败: %w", err)
	}
	return nil
}

// String 返回响应体的字符串形式
func (r *Response) String() string {
	return string(r.Body)
}

// IsSuccess 判断请求是否成功（2xx 状态码）
func (r *Response) IsSuccess() bool {
	return r.StatusCode >= 200 && r.StatusCode < 300
}

// ========== 包级便捷函数（使用全局默认客户端）==========

// Get 使用默认客户端发送 GET 请求
func Get(ctx context.Context, url string, headers ...map[string]string) (*Response, error) {
	return DefaultClient.Get(ctx, url, headers...)
}

// Post 使用默认客户端发送 POST 请求
func Post(ctx context.Context, url string, body interface{}, headers ...map[string]string) (*Response, error) {
	return DefaultClient.Post(ctx, url, body, headers...)
}

// Put 使用默认客户端发送 PUT 请求
func Put(ctx context.Context, url string, body interface{}, headers ...map[string]string) (*Response, error) {
	return DefaultClient.Put(ctx, url, body, headers...)
}

// Patch 使用默认客户端发送 PATCH 请求
func Patch(ctx context.Context, url string, body interface{}, headers ...map[string]string) (*Response, error) {
	return DefaultClient.Patch(ctx, url, body, headers...)
}

// Delete 使用默认客户端发送 DELETE 请求
func Delete(ctx context.Context, url string, headers ...map[string]string) (*Response, error) {
	return DefaultClient.Delete(ctx, url, headers...)
}

// PostForm 使用默认客户端发送 POST 表单请求
func PostForm(ctx context.Context, url string, formData string, headers ...map[string]string) (*Response, error) {
	return DefaultClient.PostForm(ctx, url, formData, headers...)
}
