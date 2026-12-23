package handler

import (
	"log/slog"

	"github.com/aurora-go/aurora/internal/errors"
	"github.com/aurora-go/aurora/internal/util"
	"github.com/gin-gonic/gin"
)

// bindParamError 统一处理参数绑定错误（BUG-007）
// 原始错误（含 Go 结构体字段名/SQL/解析细节）仅记录服务端日志，客户端只收到友好提示
func bindParamError(c *gin.Context, err error) {
	slog.Warn("请求参数解析失败", "path", c.Request.URL.Path, "method", c.Request.Method, "error", err)
	util.ResponseError(c, errors.ErrInvalidParams.WithMsg("请求参数格式错误，请检查输入"))
}
