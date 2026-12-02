package workbench

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFileContestStoreRestartRoundtrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "contest-records.json")

	store1, err := NewFileContestStore(path)
	if err != nil {
		t.Fatal(err)
	}
	in := plateauScenario()
	rec, err := ResolveContest(ContestPlayRequest{Scenario: in, Selection: ContestSelection{
		HomePlayerID: "h1", HomeJumpMs: 230, AwayJumpMs: 240,
	}})
	if err != nil {
		t.Fatal(err)
	}
	saved, err := store1.Save(rec)
	if err != nil {
		t.Fatal(err)
	}
	if saved.ID == "" || saved.SavedAt == "" {
		t.Fatal("记录应分配 ID 与保存时间")
	}

	// 文件确实落盘且包含可核对的触球时刻与触数。
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"ms": 245`) || !strings.Contains(string(raw), `"outcome": "same_reset"`) {
		t.Fatalf("落盘内容缺少核对字段：%s", raw)
	}

	// 模拟重启：用同一路径新建存储实例，应能取回完整记录。
	store2, err := NewFileContestStore(path)
	if err != nil {
		t.Fatal(err)
	}
	got, err := store2.Get(saved.ID)
	if err != nil {
		t.Fatalf("重启后读取失败：%v", err)
	}
	if got.ID != saved.ID || len(got.Contacts) != 1 || got.Contacts[0].Ms != 245 {
		t.Fatalf("重启后触球时刻核对失败：%+v", got.Contacts)
	}
	if got.HomeTouches != 0 || got.Outcome != "same_reset" || got.ScoreBefore.HomeScore != 6 {
		t.Fatalf("重启后触数/结果/比分核对失败：%+v", got)
	}
	list, err := store2.List()
	if err != nil || len(list) != 1 || list[0].ID != saved.ID {
		t.Fatalf("重启后列表失败：%+v %v", list, err)
	}

	// 再次保存同 ID 为更新而非重复。
	rec.Outcome = "same_reset"
	if _, err := store2.Save(rec); err != nil {
		t.Fatal(err)
	}
	list, _ = store2.List()
	if len(list) != 1 {
		t.Fatalf("同 ID 保存应更新，实际 %d 条", len(list))
	}

	// 删除后重启读取应 404 语义（os.ErrNotExist）。
	if err := store2.Delete(saved.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := store2.Get(saved.ID); !os.IsNotExist(err) {
		t.Fatalf("删除后应不存在，got %v", err)
	}
}

func TestFileContestStoreCorruptFileErrors(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	store, err := NewFileContestStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.List(); err == nil {
		t.Fatal("损坏的记录文件应返回错误而不是静默丢弃")
	}
}

func TestContestRecordJSONRoundTrip(t *testing.T) {
	in := contestDemo("")
	resp, err := recommend(in)
	if err != nil {
		t.Fatal(err)
	}
	rec, err := ResolveContest(ContestPlayRequest{Scenario: in, Selection: ContestSelection{
		HomePlayerID: resp.Recommendation.PlayerID,
		HomeJumpMs:   resp.Recommendation.JumpMs,
		AwayJumpMs:   resp.Recommendation.Matches[0].AwayJumpMs,
	}})
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(rec)
	if err != nil {
		t.Fatal(err)
	}
	var back ContestRecord
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatal(err)
	}
	if len(back.Contacts) != len(rec.Contacts) || back.Outcome != rec.Outcome {
		t.Fatalf("记录 JSON 往返失败：%+v vs %+v", back.Contacts, rec.Contacts)
	}
}
