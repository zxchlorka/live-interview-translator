package app

import (
	"reflect"
	"testing"
)

// Every dependency of the shipped app is set: a nil func silently disables a feature.
func TestRealDepsComplete(t *testing.T) {
	d := realDeps(nil, "dir", func(string, any) {})
	v := reflect.ValueOf(d)
	for i := 0; i < v.NumField(); i++ {
		f := v.Field(i)
		if f.Kind() == reflect.Func && f.IsNil() {
			t.Errorf("Deps.%s is nil in the real app", v.Type().Field(i).Name)
		}
	}
}

func TestStopReportsReviewFailure(t *testing.T) {
	r := newTestRig(t) // no store, no text model: the review cannot run
	r.app.d.Store = openStore(t)
	setKey(t)
	if err := r.app.Start(); err != nil {
		t.Fatal(err)
	}
	id, _ := r.app.Stop()
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, e := range r.ev {
		if p, ok := e.data.(ReviewPayload); ok && p.CallID == id && p.Error != "" {
			return
		}
	}
	t.Fatal("no review error event: the UI would wait forever")
}
