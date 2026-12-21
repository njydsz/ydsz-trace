// Package logs 子文件：模板频率排行接口（V2.2-08）。
//
// 为 MCP 工具 list_templates / diff_time_window 与前端噪音排行榜提供数据源。
// 数据来自 t_pattern_stat 聚合表（由写入管线维护）。
package logs

import (
	"strconv"

	logsmiddleware "ydsz-trace/logs/middleware"
	"ydsz-trace/logs/models"
	"ydsz-trace/pkg/api"

	"github.com/gin-gonic/gin"
)

const (
	// defaultTopTemplatesLimit 默认返回条数。
	defaultTopTemplatesLimit = 10
	// maxTopTemplatesLimit 单次最大返回条数。
	maxTopTemplatesLimit = 50
	// defaultTopTemplatesRange 默认时间窗。
	defaultTopTemplatesRange = "1h"
)

// TopTemplates 查询时间窗内命中次数最高的日志模板。
//
// 查询参数：
//   - timeRange 时间窗（1h/6h/24h/7d），默认 1h
//   - itemId    日志项 ID；0 或省略表示全部（仅 admin/未绑定用户可用）
//   - limit     返回条数，默认 10，最大 50
//
// 路由：GET /logs/patterns/top（viewer 只读权限）
func TopTemplates(c *gin.Context) {
	itemID, _ := strconv.ParseInt(c.DefaultQuery("itemId", "0"), 10, 64)

	// 行级 RBAC：指定 item 时按绑定校验；未指定（全局）时拒绝已绑定用户。
	if itemID > 0 {
		if !logsmiddleware.CheckItem(c, itemID) {
			return
		}
	} else if ids, ok := logsmiddleware.ItemIDsFromContext(c); ok && len(ids) > 0 {
		api.Fail(c, api.CodeForbidden, "已绑定用户不能查询全部日志项的模板排行")
		return
	}

	timeRange := c.DefaultQuery("timeRange", defaultTopTemplatesRange)
	limit, err := strconv.Atoi(c.DefaultQuery("limit", strconv.Itoa(defaultTopTemplatesLimit)))
	if err != nil || limit <= 0 {
		limit = defaultTopTemplatesLimit
	}
	if limit > maxTopTemplatesLimit {
		limit = maxTopTemplatesLimit
	}

	rows, err := models.TopPatterns(itemID, timeRange, limit)
	if err != nil {
		api.Fail(c, api.CodeBadRequest, "查询失败: "+err.Error())
		return
	}

	api.Success(c, "查询成功", gin.H{
		"timeRange": timeRange,
		"itemId":    itemID,
		"total":     len(rows),
		"list":      rows,
	})
}
