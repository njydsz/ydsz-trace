// Package logs 子文件：列式段读取接口（V2.1-02 接线）。
//
// 背景：写入管线已将日志按 (template_hash, hour) 聚合并压缩写入 t_log_segment，
// 但此前只有测试代码读取该表。本文件把段读取接入生产查询路径，
// 让「按模板下钻原文」可以直接命中本地段存储，避免回源 logc 读文件。
package logs

import (
	"errors"
	"strconv"

	logsmiddleware "ydsz-trace/logs/middleware"
	"ydsz-trace/logs/models"
	"ydsz-trace/logs/storage"
	"ydsz-trace/pkg/api"

	"github.com/gin-gonic/gin"
)

const (
	// segmentReadMaxRows 单次最多返回的原始行数，防止大段一次性灌入内存/前端。
	segmentReadMaxRows = 5000
	// segmentTemplateIDMaxLength 模板 ID 最大长度（sha1 hex 为 16，留足冗余）。
	segmentTemplateIDMaxLength = 128
)

// segmentRow 段解码后的单行日志。
type segmentRow struct {
	Seq   int    `json:"seq"`
	Ts    string `json:"ts"`
	Level string `json:"level"`
	Line  string `json:"line"`
}

// SegmentRead 读取指定日志项 / 日期 / 小时 /（可选）模板的列式段原文。
//
// 查询参数：
//   - itemId  必填，日志项 ID（受行级 RBAC 校验）
//   - date    必填，YYYYMMDD
//   - hour    必填，HH（00~23）
//   - templateId 可选，模板 hash；缺省时取该小时第一条段
//
// 路由：GET /logs/segments/read（viewer 只读权限）
func SegmentRead(c *gin.Context) {
	itemID, err := strconv.ParseInt(c.Query("itemId"), 10, 64)
	if err != nil || itemID <= 0 {
		api.Fail(c, api.CodeBadRequest, "itemId 参数无效")
		return
	}
	// 行级 RBAC：非 admin 用户仅能读取绑定的 item。
	if !logsmiddleware.CheckItem(c, itemID) {
		return
	}

	date := c.Query("date")
	hour := c.Query("hour")
	if !isSegmentDate(date) || !isSegmentHour(hour) {
		api.Fail(c, api.CodeBadRequest, "date/hour 参数格式无效（期望 YYYYMMDD / HH）")
		return
	}

	templateID := c.Query("templateId")
	if len(templateID) > segmentTemplateIDMaxLength {
		api.Fail(c, api.CodeBadRequest, "templateId 过长")
		return
	}

	reader := storage.NewSegmentReader(models.DB)

	var seg *models.TLogSegment
	if templateID != "" {
		seg, err = reader.ReadSegmentByTemplate(c.Request.Context(), itemID, date, hour, templateID)
	} else {
		seg, err = reader.ReadSegment(c.Request.Context(), itemID, date, hour)
	}
	if err != nil {
		if errors.Is(err, storage.ErrSegmentNotFound) {
			api.Success(c, "段不存在", gin.H{
				"itemId":     itemID,
				"date":       date,
				"hour":       hour,
				"templateId": templateID,
				"count":      0,
				"rows":       []segmentRow{},
			})
			return
		}
		api.Fail(c, api.CodeServerError, "读取列式段失败")
		return
	}

	timestamps, levels, messages, err := storage.DecodeSegmentColumns(seg.Compressed)
	if err != nil {
		api.Fail(c, api.CodeServerError, "列式段解码失败")
		return
	}

	count := len(messages)
	if count > segmentReadMaxRows {
		count = segmentReadMaxRows
	}
	rows := make([]segmentRow, 0, count)
	for i := 0; i < count; i++ {
		ts := ""
		if i < len(timestamps) {
			ts = timestamps[i]
		}
		level := ""
		if i < len(levels) {
			level = levels[i]
		}
		rows = append(rows, segmentRow{Seq: i + 1, Ts: ts, Level: level, Line: messages[i]})
	}

	api.Success(c, "读取成功", gin.H{
		"itemId":          itemID,
		"date":            date,
		"hour":            hour,
		"templateId":      seg.TemplateId,
		"lineCount":       seg.LineCount,
		"errorCount":      seg.ErrorCount,
		"warnCount":       seg.WarnCount,
		"returnedCount":   len(rows),
		"truncated":       len(messages) > segmentReadMaxRows,
		"rows":            rows,
	})
}

// isSegmentDate 校验 YYYYMMDD 纯数字格式。
func isSegmentDate(s string) bool {
	if len(s) != 8 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// isSegmentHour 校验 HH（00~23）格式。
func isSegmentHour(s string) bool {
	if len(s) != 2 || s[0] < '0' || s[0] > '2' {
		return false
	}
	if s[1] < '0' || s[1] > '9' {
		return false
	}
	if s[0] == '2' && s[1] > '3' {
		return false
	}
	return true
}
