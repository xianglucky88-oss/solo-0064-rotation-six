package workbench

// 争球记录的保存与重开核对。文件存储采用“临时文件 + fsync + 原子改名”，
// 重开服务后可按 ID 取回这一球的实际触球时刻、各队触数、得分与轮转。

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

// ContestRecordStore 是争球记录的存储抽象。
type ContestRecordStore interface {
	Save(rec *ContestRecord) (*ContestRecord, error)
	Get(id string) (*ContestRecord, error)
	List() ([]ContestRecordSummary, error)
	Delete(id string) error
}

// contestStoreDoc 是文件中的完整文档。
type contestStoreDoc struct {
	Version int              `json:"version"`
	Records []*ContestRecord `json:"records"`
}

// NewMemoryContestStore 构造仅存于内存的存储（测试与零配置 Handler 使用）。
func NewMemoryContestStore() ContestRecordStore {
	return &memoryContestStore{records: map[string]*ContestRecord{}}
}

type memoryContestStore struct {
	mu      sync.Mutex
	records map[string]*ContestRecord
}

func (s *memoryContestStore) Save(rec *ContestRecord) (*ContestRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if rec.ID == "" {
		rec.ID = newContestRecordID()
	}
	if rec.SavedAt == "" {
		rec.SavedAt = time.Now().UTC().Format(time.RFC3339)
	}
	cp := *rec
	s.records[rec.ID] = &cp
	return &cp, nil
}

func (s *memoryContestStore) Get(id string) (*ContestRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.records[id]
	if !ok {
		return nil, os.ErrNotExist
	}
	cp := *rec
	return &cp, nil
}

func (s *memoryContestStore) List() ([]ContestRecordSummary, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]ContestRecordSummary, 0, len(s.records))
	for _, rec := range s.records {
		out = append(out, contestSummary(rec))
	}
	sortSummaries(out)
	return out, nil
}

func (s *memoryContestStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.records[id]; !ok {
		return os.ErrNotExist
	}
	delete(s.records, id)
	return nil
}

// NewFileContestStore 构造基于单个 JSON 文件的原子存储。
func NewFileContestStore(path string) (ContestRecordStore, error) {
	if path == "" {
		return nil, errors.New("争球记录文件路径不能为空")
	}
	return &fileContestStore{path: path}, nil
}

type fileContestStore struct {
	path string
	mu   sync.Mutex
}

func (s *fileContestStore) loadDoc() (*contestStoreDoc, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return &contestStoreDoc{Version: contestRecordVersion, Records: []*ContestRecord{}}, nil
	}
	if err != nil {
		return nil, err
	}
	var doc contestStoreDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("争球记录文件无法读取：%w", err)
	}
	if doc.Version != contestRecordVersion {
		return nil, fmt.Errorf("不支持的争球记录版本 %d", doc.Version)
	}
	if doc.Records == nil {
		doc.Records = []*ContestRecord{}
	}
	return &doc, nil
}

func (s *fileContestStore) writeDoc(doc *contestStoreDoc) error {
	doc.Version = contestRecordVersion
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".contest-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := func() { _ = tmp.Close(); _ = os.Remove(tmpName) }
	if _, err := tmp.Write(data); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if h, err := os.Open(dir); err == nil {
		_ = h.Sync()
		_ = h.Close()
	}
	return nil
}

func (s *fileContestStore) Save(rec *ContestRecord) (*ContestRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.loadDoc()
	if err != nil {
		return nil, err
	}
	if rec.ID == "" {
		rec.ID = newContestRecordID()
	}
	if rec.SavedAt == "" {
		rec.SavedAt = time.Now().UTC().Format(time.RFC3339)
	}
	replaced := false
	for i, existing := range doc.Records {
		if existing.ID == rec.ID {
			cp := *rec
			doc.Records[i] = &cp
			replaced = true
			break
		}
	}
	if !replaced {
		cp := *rec
		doc.Records = append(doc.Records, &cp)
	}
	if err := s.writeDoc(doc); err != nil {
		return nil, err
	}
	cp := *rec
	return &cp, nil
}

func (s *fileContestStore) Get(id string) (*ContestRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.loadDoc()
	if err != nil {
		return nil, err
	}
	for _, rec := range doc.Records {
		if rec.ID == id {
			cp := *rec
			return &cp, nil
		}
	}
	return nil, os.ErrNotExist
}

func (s *fileContestStore) List() ([]ContestRecordSummary, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.loadDoc()
	if err != nil {
		return nil, err
	}
	out := make([]ContestRecordSummary, 0, len(doc.Records))
	for _, rec := range doc.Records {
		out = append(out, contestSummary(rec))
	}
	sortSummaries(out)
	return out, nil
}

func (s *fileContestStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.loadDoc()
	if err != nil {
		return err
	}
	for i, rec := range doc.Records {
		if rec.ID == id {
			doc.Records = append(doc.Records[:i], doc.Records[i+1:]...)
			return s.writeDoc(doc)
		}
	}
	return os.ErrNotExist
}

func contestSummary(rec *ContestRecord) ContestRecordSummary {
	homePlayer := ""
	for _, ev := range rec.Contacts {
		if ev.Side == "home" || ev.Side == "same" {
			homePlayer = ev.PlayerName
			break
		}
	}
	count := 0
	if rec.Recommendation != nil {
		count = rec.Recommendation.Count
	}
	return ContestRecordSummary{
		ID:         rec.ID,
		SavedAt:    rec.SavedAt,
		Label:      rec.Label,
		HomePlayer: homePlayer,
		HomeJumpMs: rec.Selection.HomeJumpMs,
		AwayJumpMs: rec.Selection.AwayJumpMs,
		Count:      count,
		Outcome:    rec.Outcome,
		Winner:     rec.Winner,
		HomeScore:  rec.ScoreAfter.HomeScore,
		AwayScore:  rec.ScoreAfter.AwayScore,
	}
}

func sortSummaries(out []ContestRecordSummary) {
	sort.Slice(out, func(i, j int) bool {
		if out[i].SavedAt != out[j].SavedAt {
			return out[i].SavedAt > out[j].SavedAt // 最新在前
		}
		return out[i].ID > out[j].ID
	})
}

func newContestRecordID() string {
	var b [6]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "rec-" + time.Now().Format("20060102-150405")
	}
	return "rec-" + time.Now().UTC().Format("20060102T150405") + "-" + hex.EncodeToString(b[:])
}
