package store

import (
	"context"
	"path/filepath"
	"testing"
)

func TestSessionsSurviveReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "sub", "speak.db") // folder does not exist yet
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	id1, err := s.SaveSession(ctx, "hometown", 5.5, []byte(`{"overall":5.5}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SaveSession(ctx, "weather", 6, []byte(`{"overall":6}`)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SaveSession(ctx, "x", 1, []byte(`not json`)); err == nil {
		t.Fatal("invalid report: want error")
	}
	s.Close()

	s, err = Open(path) // simulates an API restart
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	list, err := s.Sessions(ctx, 10)
	if err != nil || len(list) != 2 || list[0].TopicID != "weather" || list[1].Overall != 5.5 || list[0].Report != nil {
		t.Fatalf("list %+v %v", list, err)
	}
	if list[0].CreatedAt.IsZero() {
		t.Fatal("created_at not parsed")
	}
	got, ok, err := s.Session(ctx, id1)
	if err != nil || !ok || string(got.Report) != `{"overall":5.5}` {
		t.Fatalf("get %+v %v %v", got, ok, err)
	}
	if _, ok, err := s.Session(ctx, 999); ok || err != nil {
		t.Fatalf("missing: ok=%v err=%v", ok, err)
	}
	if one, _ := s.Sessions(ctx, 1); len(one) != 1 {
		t.Fatalf("limit: %d", len(one))
	}
}
