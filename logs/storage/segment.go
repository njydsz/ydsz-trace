// Package storage — 列式段存储引擎（Segment Storage Engine）。
//
// 按小时分桶存储日志聚合段数据，每条记录包含统计元信息与压缩后的列式数据。
// 写入时压缩，读取时解压；支持生命周期管理（按日期清理）。
package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	"ydsz-trace/logs/models"
)

// ErrSegmentNotFound 哨兵错误：查询的段不存在。
var ErrSegmentNotFound = errors.New("segment not found")

// SegmentWriter 段写入器。
//
// 持有 *sqlx.DB 句柄，提供段写入与删除能力。
type SegmentWriter struct {
	db *sqlx.DB
}

// SegmentReader 段读取器。
//
// 持有 *sqlx.DB 句柄，提供段查询与范围读取能力。
type SegmentReader struct {
	db *sqlx.DB
}

// NewSegmentWriter 创建 SegmentWriter 实例。
//
// 传入的 db 必须已初始化（通常直接使用 models.DB 全局句柄）。
func NewSegmentWriter(db *sqlx.DB) *SegmentWriter {
	return &SegmentWriter{db: db}
}

// NewSegmentReader 创建 SegmentReader 实例。
//
// 传入的 db 必须已初始化（通常直接使用 models.DB 全局句柄）。
func NewSegmentReader(db *sqlx.DB) *SegmentReader {
	return &SegmentReader{db: db}
}

// segmentColumns 查询段表时的列列表（不含压缩列按需选择）。
const segmentColumns = `id, item_id, client_id, seg_date, seg_hour, template_id,
       line_count, error_count, warn_count, first_ts, last_ts, compressed, created_time`

// segmentFormatVersion 列式段载荷格式版本（与 pipeline.encodeSegmentColumns 保持一致）。
const segmentFormatVersion = byte(1)

// segmentHeaderSize 列式段头部字节数：magic(4) + version(1) + rowCount(4) + 6*uint32(24)。
const segmentHeaderSize = 33

// WriteSegment 写入或更新一条列式段记录。
//
// 对 compressed 字段执行压缩后存储。若 (item_id, client_id, seg_date, seg_hour, template_id)
// 已存在则更新，利用表级 UNIQUE 约束 + INSERT OR REPLACE 语义实现幂等写入。
// 注意：唯一键必须包含 template_id，否则同小时不同模板的段会互相覆盖。
//
// ctx 用于传递取消信号，超时或取消时数据库操作会中断。
func (w *SegmentWriter) WriteSegment(ctx context.Context, seg *models.TLogSegment) error {
	if seg == nil {
		return errors.New("WriteSegment: seg is nil")
	}

	compressed, err := Compress(seg.Compressed)
	if err != nil {
		return fmt.Errorf("WriteSegment: compress failed: %w", err)
	}

	// INSERT OR REPLACE：利用 UNIQUE(item_id, client_id, seg_date, seg_hour, template_id) 实现幂等写入
	query := `INSERT OR REPLACE INTO t_log_segment
		(item_id, client_id, seg_date, seg_hour, template_id,
		 line_count, error_count, warn_count, first_ts, last_ts, compressed, created_time)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	createdTime := seg.CreatedTime
	if createdTime == "" {
		createdTime = time.Now().Format("2006-01-02 15:04:05")
	}

	_, err = w.db.ExecContext(ctx, query,
		seg.ItemId, seg.ClientId, seg.SegDate, seg.SegHour, seg.TemplateId,
		seg.LineCount, seg.ErrorCount, seg.WarnCount, seg.FirstTs, seg.LastTs,
		compressed, createdTime,
	)
	if err != nil {
		return fmt.Errorf("WriteSegment: exec failed: %w", err)
	}

	return nil
}

// ReadSegment 按 item_id + date + hour 读取该小时下的任意一条段记录。
//
// 同一 (item,date,hour) 可能包含多个模板的段，本方法按 id 升序取第一条，
// 仅用于兼容旧调用；需要精确读取请用 ReadSegmentByTemplate。
//
// 读取后自动执行解压，seg.Compressed 字段将被还原为原始列式数据。
// 段不存在时返回 ErrSegmentNotFound 哨兵错误。
func (r *SegmentReader) ReadSegment(ctx context.Context, itemID int64, date, hour string) (*models.TLogSegment, error) {
	query := `SELECT ` + segmentColumns + ` FROM t_log_segment
		WHERE item_id = ? AND seg_date = ? AND seg_hour = ?
		ORDER BY id ASC LIMIT 1`

	var seg models.TLogSegment
	err := r.db.GetContext(ctx, &seg, query, itemID, date, hour)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSegmentNotFound
		}
		return nil, fmt.Errorf("ReadSegment: query failed: %w", err)
	}

	seg.Compressed, err = r.decompress(seg.Compressed)
	if err != nil {
		return nil, fmt.Errorf("ReadSegment: %w", err)
	}
	return &seg, nil
}

// ReadSegmentByTemplate 按 item_id + date + hour + template_id 精确读取段记录。
//
// 适用于已知模板 hash 的场景（如按模板下钻原文）。
// 段不存在时返回 ErrSegmentNotFound 哨兵错误。
func (r *SegmentReader) ReadSegmentByTemplate(ctx context.Context, itemID int64, date, hour, templateID string) (*models.TLogSegment, error) {
	query := `SELECT ` + segmentColumns + ` FROM t_log_segment
		WHERE item_id = ? AND seg_date = ? AND seg_hour = ? AND template_id = ?
		ORDER BY id ASC LIMIT 1`

	var seg models.TLogSegment
	err := r.db.GetContext(ctx, &seg, query, itemID, date, hour, templateID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSegmentNotFound
		}
		return nil, fmt.Errorf("ReadSegmentByTemplate: query failed: %w", err)
	}

	seg.Compressed, err = r.decompress(seg.Compressed)
	if err != nil {
		return nil, fmt.Errorf("ReadSegmentByTemplate: %w", err)
	}
	return &seg, nil
}

// decompress 解压段的 compressed 字段，统一错误上下文。
func (r *SegmentReader) decompress(data []byte) ([]byte, error) {
	decompressed, err := Decompress(data)
	if err != nil {
		return nil, fmt.Errorf("decompress failed: %w", err)
	}
	return decompressed, nil
}

// DecodeSegmentColumns 将列式段载荷解码为 timestamp / level / message 三列。
//
// 载荷布局由 pipeline.encodeSegmentColumns 定义：
//	[magic(4B)][version(1B)][rowCount(4B)]
//	[tsCount(4B)][tsOff(4B)][lvCount(4B)][lvOff(4B)][msgCount(4B)][msgOff(4B)]
//	[tsBlob][lvBlob][msgBlob]，每个 blob 内部为重复的 [len(4B)][bytes]。
//
// 空载荷返回三个 nil 切片与 nil error。
func DecodeSegmentColumns(data []byte) (timestamps, levels, messages []string, err error) {
	if len(data) == 0 {
		return nil, nil, nil, nil
	}
	if len(data) < segmentHeaderSize {
		return nil, nil, nil, fmt.Errorf("DecodeSegmentColumns: payload too short (%d bytes)", len(data))
	}
	if string(data[0:4]) != "YDSG" {
		return nil, nil, nil, fmt.Errorf("DecodeSegmentColumns: invalid magic")
	}
	if data[4] != segmentFormatVersion {
		return nil, nil, nil, fmt.Errorf("DecodeSegmentColumns: unsupported version %d", data[4])
	}

	rowCount := beU32(data[5:9])
	tsCount, tsOff := beU32(data[9:13]), beU32(data[13:17])
	lvCount, lvOff := beU32(data[17:21]), beU32(data[21:25])
	msgCount, msgOff := beU32(data[25:29]), beU32(data[29:33])

	if !(segmentHeaderSize <= tsOff && tsOff <= lvOff && lvOff <= msgOff && msgOff <= uint32(len(data))) {
		return nil, nil, nil, fmt.Errorf("DecodeSegmentColumns: invalid column offsets")
	}
	if tsCount != rowCount || lvCount != rowCount || msgCount != rowCount {
		return nil, nil, nil, fmt.Errorf("DecodeSegmentColumns: row count mismatch (row=%d ts=%d lv=%d msg=%d)",
			rowCount, tsCount, lvCount, msgCount)
	}

	timestamps, err = decodeStringColumn(data[tsOff:lvOff])
	if err != nil {
		return nil, nil, nil, fmt.Errorf("DecodeSegmentColumns: timestamps: %w", err)
	}
	levels, err = decodeStringColumn(data[lvOff:msgOff])
	if err != nil {
		return nil, nil, nil, fmt.Errorf("DecodeSegmentColumns: levels: %w", err)
	}
	messages, err = decodeStringColumn(data[msgOff:])
	if err != nil {
		return nil, nil, nil, fmt.Errorf("DecodeSegmentColumns: messages: %w", err)
	}
	return timestamps, levels, messages, nil
}

// decodeStringColumn 解码 [len(4B)][bytes] 重复序列，返回字符串切片。
func decodeStringColumn(data []byte) ([]string, error) {
	values := make([]string, 0, len(data)/8)
	off := 0
	for off < len(data) {
		if off+4 > len(data) {
			return nil, fmt.Errorf("decodeStringColumn: truncated length header at %d", off)
		}
		n := int(beU32(data[off : off+4]))
		off += 4
		if n < 0 || off+n > len(data) {
			return nil, fmt.Errorf("decodeStringColumn: invalid value length %d at %d", n, off)
		}
		values = append(values, string(data[off:off+n]))
		off += n
	}
	return values, nil
}

// beU32 读取大端 uint32。
func beU32(b []byte) uint32 {
	return uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
}

// EncodeSegmentColumns 将 timestamp / level / message 三列编码为列式字节流，
// 与 DecodeSegmentColumns 互为逆操作。写入管线与测试共用此函数，避免格式分叉。
//
// 布局：
//	[magic(4B)][version(1B)][rowCount(4B)]
//	[tsCount(4B)][tsOff(4B)][lvCount(4B)][lvOff(4B)][msgCount(4B)][msgOff(4B)]
//	[tsBlob][lvBlob][msgBlob]，每个 blob 内部为重复的 [len(4B)][bytes]。
func EncodeSegmentColumns(timestamps, levels, messages []string) []byte {
	tsBlob := encodeStringColumn(timestamps)
	lvBlob := encodeStringColumn(levels)
	msgBlob := encodeStringColumn(messages)

	header := make([]byte, 0, segmentHeaderSize+len(tsBlob)+len(lvBlob)+len(msgBlob))
	header = append(header, 'Y', 'D', 'S', 'G')
	header = append(header, segmentFormatVersion)
	header = append(header, u32(uint32(len(messages)))...)
	header = append(header, make([]byte, 24)...) // 占位 3 组 (count, offset)

	blob := header
	blob = append(blob, tsBlob...)
	blob = append(blob, lvBlob...)
	blob = append(blob, msgBlob...)

	putU32(blob[9:], uint32(len(timestamps)))
	putU32(blob[13:], uint32(segmentHeaderSize))
	putU32(blob[17:], uint32(len(levels)))
	putU32(blob[21:], uint32(segmentHeaderSize+len(tsBlob)))
	putU32(blob[25:], uint32(len(messages)))
	putU32(blob[29:], uint32(segmentHeaderSize+len(tsBlob)+len(lvBlob)))

	return blob
}

// encodeStringColumn 将字符串列编码为 [len(4B)][bytes] 重复序列。
func encodeStringColumn(values []string) []byte {
	out := make([]byte, 0, len(values)*8)
	for _, v := range values {
		out = append(out, u32(uint32(len(v)))...)
		out = append(out, v...)
	}
	return out
}

// u32 将 uint32 编码为主机大端 4 字节。
func u32(v uint32) []byte {
	return []byte{byte(v >> 24), byte(v >> 16), byte(v >> 8), byte(v)}
}

// putU32 以大端写入 uint32 到 dst（dst 长度须 >= 4）。
func putU32(dst []byte, v uint32) {
	dst[0] = byte(v >> 24)
	dst[1] = byte(v >> 16)
	dst[2] = byte(v >> 8)
	dst[3] = byte(v)
}

// QuerySegments 批量读取指定日期、小时范围内的段记录。
//
// startHour / endHour 为闭区间，格式 "00"~"23"（如 "09", "17"）。
// 结果按 seg_hour 升序排列。返回的每条记录 compressed 字段均已解压。
func (r *SegmentReader) QuerySegments(ctx context.Context, itemID int64, date string, startHour, endHour string) ([]*models.TLogSegment, error) {
	query := `SELECT ` + segmentColumns + ` FROM t_log_segment
		WHERE item_id = ? AND seg_date = ? AND seg_hour >= ? AND seg_hour <= ?
		ORDER BY seg_hour ASC`

	var rows []models.TLogSegment
	err := r.db.SelectContext(ctx, &rows, query, itemID, date, startHour, endHour)
	if err != nil {
		return nil, fmt.Errorf("QuerySegments: query failed: %w", err)
	}

	result := make([]*models.TLogSegment, 0, len(rows))
	for i := range rows {
		decompressed, err := Decompress(rows[i].Compressed)
		if err != nil {
			return nil, fmt.Errorf("QuerySegments: decompress failed at row %d: %w", i, err)
		}
		rows[i].Compressed = decompressed
		result = append(result, &rows[i])
	}

	return result, nil
}

// DeleteSegmentsBefore 清理 beforeDate 之前的所有段记录（按 seg_date 比较）。
//
// beforeDate 格式 YYYYMMDD（如 "20250701"）。
// 返回被删除的记录行数。
func (w *SegmentWriter) DeleteSegmentsBefore(ctx context.Context, beforeDate string) (int64, error) {
	query := `DELETE FROM t_log_segment WHERE seg_date < ?`

	res, err := w.db.ExecContext(ctx, query, beforeDate)
	if err != nil {
		return 0, fmt.Errorf("DeleteSegmentsBefore: exec failed: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("DeleteSegmentsBefore: rows affected failed: %w", err)
	}

	return affected, nil
}
