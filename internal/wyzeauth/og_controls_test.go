package wyzeauth

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestSetOGSpotlightWaitsForReadback(t *testing.T) {
	calls := 0
	c := fake(t, func(r *http.Request) string {
		calls++
		body, _ := io.ReadAll(r.Body)
		if r.Header.Get("Authorization") != "test-token" {
			t.Fatal("authorization")
		}
		if calls == 1 {
			if r.URL.String() != actionURL {
				t.Fatal("action route")
			}
			var request struct {
				Capabilities []struct {
					IID        int
					Name       string
					Properties []struct{ Prop, Value string }
				}
			}
			if json.Unmarshal(body, &request) != nil || len(request.Capabilities) != 1 || request.Capabilities[0].IID != 7 || request.Capabilities[0].Name != "spotlight" || len(request.Capabilities[0].Properties) != 1 || request.Capabilities[0].Properties[0].Prop != "on" || request.Capabilities[0].Properties[0].Value != "1" {
				t.Fatal("wrong OG control")
			}
			return `{"code":1}`
		}
		if r.URL.String() != propURL {
			t.Fatal("readback route")
		}
		if calls == 2 {
			return `{"code":1,"data":{"capabilities":[{"iid":7,"name":"spotlight","properties":{"on":false}}]}}`
		}
		return `{"code":1,"data":{"capabilities":[{"iid":7,"name":"spotlight","properties":{"on":true}}]}}`
	})
	on, err := c.SetOGSpotlight(context.Background(), "test-token", "GW_GC1_TEST", 7, true)
	if err != nil || !on || calls != 3 {
		t.Fatal(on, err, calls)
	}
}

func TestOGStates(t *testing.T) {
	for i, items := range []string{
		`{"iid":5,"name":"spotlight","properties":{"on":"0"}},{"iid":4,"name":"siren","properties":{"state":true}}`,
		`{"iid":0,"name":"spotlight","properties":{"on":true}}`,
		`{"iid":5,"name":"spotlight","properties":{}}`,
		`{"iid":4,"name":"siren","properties":{"state":0}},{"iid":4,"name":"siren","properties":{"state":1}}`,
	} {
		c := fake(t, func(r *http.Request) string {
			b, _ := io.ReadAll(r.Body)
			if r.URL.String() != propURL || r.Header.Get("Authorization") != "test-token" || strings.Contains(string(b), "test-token") || !strings.Contains(string(b), "GW_GC1_TEST") {
				t.Fatal("request")
			}
			return `{"code":1,"data":{"capabilities":[` + items + `]}}`
		})
		s, e := c.OGStates(context.Background(), "test-token", "GW_GC1_TEST")
		if i == 0 {
			if e != nil || s.Spotlight == nil || *s.Spotlight || s.Siren == nil || !*s.Siren {
				t.Fatal("bad state")
			}
		} else if e == nil || s != (OGStates{}) {
			t.Fatal("ambiguous state")
		}
	}
}

func TestSetOGSirenConfirmsOff(t *testing.T) {
	calls := 0
	c := fake(t, func(r *http.Request) string {
		calls++
		if calls == 1 {
			body, _ := io.ReadAll(r.Body)
			if r.URL.String() != actionURL || !strings.Contains(string(body), `"name":"siren-off"`) || strings.Contains(string(body), "spotlight") {
				t.Fatal("wrong siren action")
			}
			return `{"code":1}`
		}
		if r.URL.String() != propURL {
			t.Fatal("expected state readback")
		}
		return `{"code":1,"data":{"capabilities":[{"iid":6,"name":"siren","properties":{"state":0}}]}}`
	})
	active, err := c.SetOGSiren(context.Background(), "test-token", "GW_GC1_TEST", 6, false)
	if err != nil || active || calls != 2 {
		t.Fatal(active, err, calls)
	}
}

func TestSetOGSirenAcceptsNullStateAfterAction(t *testing.T) {
	calls := 0
	c := fake(t, func(r *http.Request) string {
		calls++
		if calls == 1 {
			return `{"code":1}`
		}
		return `{"code":1,"data":{"capabilities":[{"iid":6,"name":"siren","properties":{"state":null}}]}}`
	})
	active, err := c.SetOGSiren(context.Background(), "test-token", "GW_GC1_TEST", 6, false)
	if err != nil || active || calls != 2 {
		t.Fatalf("active=%v err=%v calls=%d", active, err, calls)
	}
}

func TestOGStatesSirenNullPreservesCapability(t *testing.T) {
	c := fake(t, func(r *http.Request) string {
		return `{"code":1,"data":{"capabilities":[{"iid":7,"name":"spotlight","properties":{"on":false}},{"iid":6,"name":"siren","properties":{"state":null}}]}}`
	})
	s, err := c.OGStates(context.Background(), "test-token", "GW_GC1_TEST")
	if err != nil {
		t.Fatal(err)
	}
	if s.Spotlight == nil || *s.Spotlight || s.SpotlightIID != 7 {
		t.Fatalf("unexpected spotlight state: %+v", s)
	}
	if !s.HasSiren || s.SirenIID != 6 || s.Siren != nil {
		t.Fatalf("unexpected siren state: %+v", s)
	}
}
