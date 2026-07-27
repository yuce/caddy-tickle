package caddy_tickle_test

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	caddy_tickle "codeberg.org/yuce/caddy-tickle"
)

func TestAdapter_Adapt(t *testing.T) {
	tickleB, err := os.ReadFile("testdata/fixture.tkl")
	if err != nil {
		t.Fatal(err)
	}
	ad := caddy_tickle.Adapter{}
	resB, _, err := ad.Adapt(tickleB, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("result:\n%s", string(resB))
	resM := map[string]any{}
	if err := json.Unmarshal(resB, &resM); err != nil {
		t.Fatal(err)
	}
	targetB, err := os.ReadFile("testdata/fixture.json")
	if err != nil {
		t.Fatal(err)
	}
	targetM := map[string]any{}
	if err := json.Unmarshal(targetB, &targetM); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(targetM, resM) {
		t.Fatalf("not equal")
	}
}
