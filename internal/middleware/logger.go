package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"
	"sync"
	"time"

	"gin-web-01/internal/model"
	"gin-web-01/pkg/logger"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// bodyLogWriter 自定义 ResponseWriter，用于捕获响应体
type bodyLogWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w *bodyLogWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

// isFileUpload 判断是否为文件上传请求
func isFileUpload(contentType string) bool {
	return strings.Contains(contentType, "multipart/form-data") ||
		strings.Contains(contentType, "application/octet-stream") ||
		strings.Contains(contentType, "image/") ||
		strings.Contains(contentType, "video/") ||
		strings.Contains(contentType, "audio/")
}

// isListResponse 判断响应是否为列表接口（包含分页数据）
func isListResponse(body []byte) bool {
	var resp map[string]interface{}
	if err := json.Unmarshal(body, &resp); err != nil {
		return false
	}
	data, ok := resp["data"]
	if !ok {
		return false
	}
	dataMap, ok := data.(map[string]interface{})
	if !ok {
		return false
	}
	_, hasList := dataMap["list"]
	_, hasTotal := dataMap["total"]
	return hasList && hasTotal
}

// ---- 访问日志写入 MySQL（异步） ----

var (
	mysqlLogDB    *gorm.DB
	mysqlLogTable string
	mysqlLogCh    chan *model.AccessLog
	mysqlLogOnce  sync.Once
)

// EnableMySQLAccessLog 开启把访问日志异步写入 MySQL。
// 调用方需保证 db 不为 nil；table 为空时使用 access_log。
// 该函数只生效一次，后续调用会被忽略。
func EnableMySQLAccessLog(db *gorm.DB, table string) {
	if db == nil {
		return
	}
	mysqlLogOnce.Do(func() {
		mysqlLogDB = db
		mysqlLogTable = strings.TrimSpace(table)
		if mysqlLogTable == "" {
			mysqlLogTable = "access_log"
		}
		// 缓冲通道，避免阻塞请求；满了直接丢弃，保证业务可用
		mysqlLogCh = make(chan *model.AccessLog, 1024)
		go consumeMySQLAccessLog()
	})
}

// consumeMySQLAccessLog 后台消费协程，批量写入降低 DB 压力
func consumeMySQLAccessLog() {
	const batchSize = 50
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	buf := make([]*model.AccessLog, 0, batchSize)
	flush := func() {
		if len(buf) == 0 {
			return
		}
		if err := mysqlLogDB.Table(mysqlLogTable).Create(&buf).Error; err != nil {
			logger.Error("write access log to mysql failed", zap.Error(err), zap.Int("count", len(buf)))
		}
		buf = buf[:0]
	}

	for {
		select {
		case item, ok := <-mysqlLogCh:
			if !ok {
				flush()
				return
			}
			buf = append(buf, item)
			if len(buf) >= batchSize {
				flush()
			}
		case <-ticker.C:
			flush()
		}
	}
}

// asyncSaveAccessLog 非阻塞投递；通道满则丢弃并打 warn 日志
func asyncSaveAccessLog(log *model.AccessLog) {
	if mysqlLogCh == nil {
		return
	}
	select {
	case mysqlLogCh <- log:
	default:
		logger.Warn("access log channel is full, drop one record")
	}
}

// Logger 访问日志中间件
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		// 读取请求体（忽略文件/图片上传）
		var requestBody string
		contentType := c.GetHeader("Content-Type")
		if !isFileUpload(contentType) && c.Request.Body != nil {
			bodyBytes, err := io.ReadAll(c.Request.Body)
			if err == nil {
				requestBody = string(bodyBytes)
				// 将 body 写回，供后续 handler 读取
				c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
			}
		}

		// 替换 writer 以捕获响应体
		blw := &bodyLogWriter{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = blw

		c.Next()

		cost := time.Since(start)

		// 处理响应体日志
		var responseBody string
		respBytes := blw.body.Bytes()
		if len(respBytes) > 0 && strings.Contains(c.Writer.Header().Get("Content-Type"), "application/json") {
			if !isListResponse(respBytes) {
				// 非列表接口，记录响应体（限制长度避免日志过大）
				if len(respBytes) > 2048 {
					responseBody = string(respBytes[:2048]) + "...(truncated)"
				} else {
					responseBody = string(respBytes)
				}
			} else {
				responseBody = "[list response, skipped]"
			}
		}

		errMsg := c.Errors.ByType(gin.ErrorTypePrivate).String()
		traceID := GetTraceID(c)

		fields := []zap.Field{
			zap.String("trace_id", traceID),
			zap.Int("status", c.Writer.Status()),
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.String("query", query),
			zap.String("ip", c.ClientIP()),
			zap.String("ua", c.Request.UserAgent()),
			zap.Duration("cost", cost),
			zap.String("errors", errMsg),
		}

		if requestBody != "" {
			fields = append(fields, zap.String("request_body", requestBody))
		}
		if responseBody != "" {
			fields = append(fields, zap.String("response_body", responseBody))
		}

		logger.Info("http request", fields...)

		// 可选：异步写入 MySQL
		if mysqlLogCh != nil {
			asyncSaveAccessLog(&model.AccessLog{
				TraceID:      traceID,
				Method:       c.Request.Method,
				Path:         path,
				Query:        query,
				Status:       c.Writer.Status(),
				IP:           c.ClientIP(),
				UserAgent:    c.Request.UserAgent(),
				CostMs:       cost.Milliseconds(),
				RequestBody:  truncate(requestBody, 4096),
				ResponseBody: truncate(responseBody, 4096),
				ErrMsg:       truncate(errMsg, 1024),
				CreatedAt:    start,
			})
		}
	}
}

func truncate(s string, max int) string {
	if max <= 0 || len(s) <= max {
		return s
	}
	return s[:max] + "...(truncated)"
}
