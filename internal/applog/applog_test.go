package applog

import (
	"strings"
	"testing"
)

func TestRedactHidesSecretsAndPhotos(t *testing.T) {
	got := Body([]byte(`{"username":"a","password":"hunter2","ai":{"api_key":"sk-1"},"img":"data:image/jpeg;base64,AAAA"}`), "application/json")
	s, _ := got.(string)
	for _, bad := range []string{"hunter2", "sk-1", "AAAA"} {
		if strings.Contains(s, bad) {
			t.Errorf("%q leaked: %s", bad, s)
		}
	}
	if !strings.Contains(s, `"username":"a"`) {
		t.Errorf("plain fields should stay: %s", s)
	}
}

func TestRingKeepsNewestInOrder(t *testing.T) {
	for i := 0; i < Size+5; i++ {
		Add("log", "m", i)
	}
	ev := Snapshot()
	if len(ev) != Size || ev[len(ev)-1].Data != Size+4 || ev[0].Data != 5 {
		t.Fatalf("got %d events, first %v last %v", len(ev), ev[0].Data, ev[len(ev)-1].Data)
	}
}
