// Package entities contains hardware-confirmed Camera.UI sensor adapters.
// Registration is intentionally deferred until a real backend is validated.
package entities

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	cui "github.com/cameraui/sdk/go"
)

var ErrUnsupported = errors.New("capability is not supported by the validated hardware backend")
var ErrUnconfirmed = errors.New("hardware did not confirm the requested state")

// BinaryBackend must return the observed state after the device acknowledges
// and/or reports it. A successful HTTP response alone is not confirmation.
type BinaryBackend interface {
	SetAndRead(ctx context.Context, on bool) (bool, error)
}

type binaryControl struct {
	mu      sync.Mutex
	backend BinaryBackend
}

func (c *binaryControl) set(on bool, syncState func(bool) error) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.backend == nil {
		return ErrUnsupported
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	actual, err := c.backend.SetAndRead(ctx, on)
	if err != nil {
		return err
	}
	if actual != on {
		return ErrUnconfirmed
	}
	return syncState(actual)
}

// Spotlight exposes only on/off; no invented brightness or color controls.
type Spotlight struct {
	*cui.LightControl
	control binaryControl
}

func NewSpotlight(deviceID string, backend BinaryBackend) (*Spotlight, error) {
	if strings.TrimSpace(deviceID) == "" || backend == nil {
		return nil, ErrUnsupported
	}
	return &Spotlight{LightControl: cui.NewLightControl("Spotlight", cui.WithNativeID(deviceID+":spotlight")), control: binaryControl{backend: backend}}, nil
}
func (s *Spotlight) syncState(on bool) error {
	if on {
		return s.LightControl.SetOn()
	}
	return s.LightControl.SetOff()
}
func (s *Spotlight) SetOn() error                    { return s.control.set(true, s.syncState) }
func (s *Spotlight) SetOff() error                   { return s.control.set(false, s.syncState) }
func (s *Spotlight) SetBrightness(int) error         { return ErrUnsupported }
func (s *Spotlight) SetColorTemperature(int) error   { return ErrUnsupported }
func (s *Spotlight) SetColor(float64, float64) error { return ErrUnsupported }

// Siren represents the independent alarm, not arbitrary audio playback.
type Siren struct {
	*cui.SirenControl
	control binaryControl
}

func NewSiren(deviceID string, backend BinaryBackend) (*Siren, error) {
	if strings.TrimSpace(deviceID) == "" || backend == nil {
		return nil, ErrUnsupported
	}
	return &Siren{SirenControl: cui.NewSirenControl("Siren", cui.WithNativeID(deviceID+":siren")), control: binaryControl{backend: backend}}, nil
}
func (s *Siren) syncState(on bool) error {
	if on {
		return s.SirenControl.SetActive()
	}
	return s.SirenControl.SetInactive()
}
func (s *Siren) SetActive() error    { return s.control.set(true, s.syncState) }
func (s *Siren) SetInactive() error  { return s.control.set(false, s.syncState) }
func (s *Siren) SetVolume(int) error { return ErrUnsupported }
