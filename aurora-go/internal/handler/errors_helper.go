package handler

import (
	"fmt"
	"log/slog"
	"strconv"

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

// resolveUpdateID 解析分类/标签保存接口的更新目标 ID
// 兼容前端 POST body 携带 id（含 id:null 走新增）、query ?id= 与路径参数 :id；均未提供时返回 0
func resolveUpdateID(c *gin.Context, bodyID uint) (uint, error) {
	if idStr := c.Param("id"); idStr != "" {
		id, err := strconv.ParseUint(idStr, 10, 64)
		if err != nil || id == 0 {
			return 0, fmt.Errorf("invalid path id %q", idStr)
		}
		return uint(id), nil
	}
	if idStr := c.Query("id"); idStr != "" {
		id, err := strconv.ParseUint(idStr, 10, 64)
		if err != nil || id == 0 {
			return 0, fmt.Errorf("invalid query id %q", idStr)
		}
		return uint(id), nil
	}
	return bodyID, nil
}
