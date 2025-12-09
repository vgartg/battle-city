package save

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"battlecity/internal/level"
)

func TestRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "save.json")
	d, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	d.Unlock(12)
	d.Settings.Mute = true
	d.Own[2] = level.New()
	d.AddRecord(4, 5000, time.Now())
	if err := d.Write(); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Unlocked != 12 || !got.Settings.Mute || got.Own[2] == nil || got.Own[0] != nil || len(got.Survival) != 1 {
		t.Errorf("read back %+v", got)
	}
}

func TestBrokenFileIsKept(t *testing.T) {
	path := filepath.Join(t.TempDir(), "save.json")
	os.WriteFile(path, []byte("{oops"), 0o644)
	d, err := Load(path)
	if err == nil || d.Unlocked != 1 {
		t.Errorf("err %v, data %+v", err, d)
	}
	if _, err := os.Stat(path + ".broken"); err != nil {
		t.Error("the broken file is gone")
	}
}

func TestTopTen(t *testing.T) {
	d := New()
	for i := 1; i <= 12; i++ {
		if place := d.AddRecord(i, i*100, time.Now()); place != 1 {
			t.Errorf("run %d got place %d", i, place)
		}
	}
	if len(d.Survival) != 10 || d.Survival[9].Score != 300 {
		t.Errorf("board: %+v", d.Survival)
	}
	if place := d.AddRecord(1, 50, time.Now()); place != 0 {
		t.Errorf("a poor run got place %d", place)
	}
}
