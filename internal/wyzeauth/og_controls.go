package wyzeauth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Wire model checked against wyzeapy 0.9.3 devicemgmt_get_iot_props_list.
// An omitted or unrecognized property must never be reported as "off".
type OGStates struct {
	Spotlight, Siren *bool
	SpotlightIID     int
	HasSiren         bool
	SirenIID         int
}

const propURL = "https://devicemgmt-service-beta.wyze.com/device-management/api/device-property/get_iot_prop"
const actionURL = "https://devicemgmt-service-beta.wyze.com/device-management/api/action/run_action"

// SetOGSpotlight uses the capability IID observed at camera registration and confirms by readback.
func (c *Client) SetOGSpotlight(ctx context.Context, access, id string, iid int, on bool) (bool, error) {
	if access == "" || !devicePattern.MatchString(id) || !strings.HasPrefix(id, "GW_GC1_") || iid < 1 || iid > 64 {
		return false, errors.New("missing OG identity or token")
	}
	value := "0"
	if on {
		value = "1"
	}
	return c.setOGControl(ctx, access, id, "spotlight", map[string]any{"iid": iid, "name": "spotlight", "properties": []map[string]string{{"prop": "on", "value": value}}}, on)
}

// SetOGSiren runs the Wyze siren action and confirms state when reported.
func (c *Client) SetOGSiren(ctx context.Context, access, id string, iid int, on bool) (bool, error) {
	if access == "" || !devicePattern.MatchString(id) || !strings.HasPrefix(id, "GW_GC1_") || len(id) <= 7 {
		return false, errors.New("missing OG identity or token")
	}
	action := "siren-off"
	if on {
		action = "siren-on"
	}
	cap := map[string]any{"name": "siren", "functions": []map[string]any{{"name": action, "in": map[string]any{}}}}
	if iid > 0 && iid <= 64 {
		cap["iid"] = iid
	}
	return c.setOGControl(ctx, access, id, "siren", cap, on)
}

func (c *Client) setOGControl(ctx context.Context, access, id, name string, capability map[string]any, on bool) (bool, error) {
	body, err := json.Marshal(map[string]any{
		"nonce":         c.now().UnixMilli(),
		"targetInfo":    map[string]string{"id": id, "productModel": "GW_GC1", "type": "DEVICE"},
		"transactionId": "0a5b20591fedd4du1b93f90743ba0csd",
		"capabilities":  []map[string]any{capability},
	})
	if err != nil {
		return false, err
	}
	var resp struct{ Code int }
	if err = c.post(ctx, actionURL, body, map[string]string{"authorization": access}, &resp); err != nil {
		return false, err
	}
	if resp.Code != 1 {
		return false, fmt.Errorf("OG %s action rejected", name)
	}
	for {
		states, err := c.OGStates(ctx, access, id)
		actual := states.Spotlight
		if name == "siren" {
			actual = states.Siren
			if err == nil && actual == nil {
				return on, nil
			}
		}
		if err == nil && actual != nil && *actual == on {
			return on, nil
		}
		if err != nil && ctx.Err() != nil {
			return false, ctx.Err()
		}
		timer := time.NewTimer(250 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return false, fmt.Errorf("OG %s did not confirm requested state", name)
		case <-timer.C:
		}
	}
}

func (c *Client) OGStates(ctx context.Context, access, id string) (OGStates, error) {
	var states OGStates
	if access == "" || !devicePattern.MatchString(id) || !strings.HasPrefix(id, "GW_GC1_") || len(id) <= 7 {
		return states, errors.New("missing OG identity or token")
	}
	body, err := json.Marshal(map[string]any{
		"nonce":      c.now().UnixMilli(),
		"targetInfo": map[string]string{"id": id, "productModel": "GW_GC1", "type": "DEVICE"},
		"capabilities": []map[string]any{
			{"iid": 2, "name": "camera", "properties": []string{"motion-detect", "speaker", "microphone"}},
			{"iid": 1, "name": "iot-device", "properties": []string{"iot-state", "iot-power"}},
			{"iid": 5, "name": "spotlight", "properties": []string{"on"}},
			{"iid": 4, "name": "siren", "properties": []string{"state"}},
		},
	})
	if err != nil {
		return states, err
	}
	var resp struct {
		Code int
		Data map[string]json.RawMessage
	}

	if err = c.post(ctx, propURL, body, map[string]string{"authorization": access}, &resp); err != nil {
		return states, err
	}
	invalid := errors.New("unconfirmed OG properties")
	if resp.Code != 1 {
		return states, errors.New("OG properties rejected by cloud")
	}
	var caps []struct {
		IID        int
		Name       string
		Properties map[string]json.RawMessage
	}
	if err := json.Unmarshal(resp.Data["capabilities"], &caps); err != nil || caps == nil {
		keys := make([]string, 0, len(resp.Data))
		for key := range resp.Data {
			keys = append(keys, key)
		}
		return states, fmt.Errorf("OG properties shape, keys %v", keys)
	}
	for _, cap := range caps {
		var dst **bool
		var key string
		switch {
		case cap.Name == "spotlight" && cap.IID > 0 && cap.IID <= 64:
			dst, key = &states.Spotlight, "on"
			states.SpotlightIID = cap.IID
		case cap.Name == "siren" && cap.IID > 0 && cap.IID <= 64:
			dst, key = &states.Siren, "state"
			states.HasSiren = true
			states.SirenIID = cap.IID
		default:
			continue
		}
		if *dst != nil {
			return OGStates{}, invalid
		}
		var v bool
		switch string(cap.Properties[key]) {
		case "true", "1", `"1"`:
			v = true
		case "false", "0", `"0"`:
			v = false
		default:
			if cap.Name == "siren" && (len(cap.Properties[key]) == 0 || string(cap.Properties[key]) == "null") {
				continue
			}
			return OGStates{}, fmt.Errorf("OG %s property value unsupported: %.80s", cap.Name, cap.Properties[key])
		}
		*dst = &v
	}
	if states == (OGStates{}) {
		ids := make([]string, 0, len(caps))
		for _, cap := range caps {
			ids = append(ids, fmt.Sprintf("%d/%s", cap.IID, cap.Name))
		}
		return states, fmt.Errorf("OG spotlight absent from capabilities %v", ids)
	}
	return states, nil
}
