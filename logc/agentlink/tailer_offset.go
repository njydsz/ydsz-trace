package agentlink

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// tailOffsetEntry 单个跟踪项的位点快照。
//
// Size 记录写入时的文件大小，用于校验文件是否被截断/轮换成更小的文件：
// 若当前文件小于已记录 offset，说明文件已轮换或重建，此时丢弃旧位点。
type tailOffsetEntry struct {
	Path    string `json:"path"`
	Offset  int64  `json:"offset"`
	Size    int64  `json:"size"`
	Updated string `json:"updated"`
}

// TailOffsetStore 跟踪位点持久化（JSON 文件，原子写）。
//
// 背景：Tailer 此前固定从文件末尾开始，进程重启后停机期间的增量永久丢失。
// 本存储把每个 item 的最后读取偏移落盘，重启后从该位置续采。
type TailOffsetStore struct {
	mu      sync.Mutex
	path    string
	entries map[string]tailOffsetEntry
}

// NewTailOffsetStore 创建位点存储并加载已有数据。
//
// dir 为空时使用 temp/logc；文件不存在时按空存储处理（不报错）。
func NewTailOffsetStore(dir string) (*TailOffsetStore, error) {
	if dir == "" {
		dir = filepath.Join("temp", "logc")
	}
	path := filepath.Join(dir, "tail-offsets.json")
	s := &TailOffsetStore{
		path:    path,
		entries: make(map[string]tailOffsetEntry),
	}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

// load 读取位点文件；文件不存在视为空。
func (s *TailOffsetStore) load() error {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if len(data) == 0 {
		return nil
	}
	var entries map[string]tailOffsetEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		// 损坏文件：不阻断启动，按空位点处理（最坏情况是重读部分历史）。
		log.Printf("[tailer-offset] 位点文件解析失败，按空处理: %v", err)
		return nil
	}
	if entries != nil {
		s.entries = entries
	}
	return nil
}

// Get 返回 key 对应的可用起始偏移。
//
// currentSize 为当前文件大小；仅当 0 < offset <= currentSize 时才认为位点有效，
// 避免文件截断/轮换后从错误位置读取。
func (s *TailOffsetStore) Get(key string, currentSize int64) (int64, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.entries[key]
	if !ok || e.Offset <= 0 || e.Offset > currentSize {
		return 0, false
	}
	return e.Offset, true
}

// Update 更新位点（内存）。
func (s *TailOffsetStore) Update(key, path string, offset, size int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries[key] = tailOffsetEntry{
		Path:    path,
		Offset:  offset,
		Size:    size,
		Updated: time.Now().Format(time.RFC3339),
	}
}

// Save 原子落盘（临时文件 + rename），失败返回错误由调用方记录日志。
func (s *TailOffsetStore) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := json.Marshal(s.entries)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), "tail-offsets-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, s.path)
}
