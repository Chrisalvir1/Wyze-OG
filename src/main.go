package main

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/Chrisalvir1/Wyze-OG/internal/entities"
	"github.com/Chrisalvir1/Wyze-OG/internal/gwellbridge"
	"github.com/Chrisalvir1/Wyze-OG/internal/hoststream"
	"github.com/Chrisalvir1/Wyze-OG/internal/talkback"
	"github.com/Chrisalvir1/Wyze-OG/internal/wyzeauth"
	cui "github.com/cameraui/sdk/go"
)

type cameraSource struct {
	source   *hoststream.AVSource
	talk     *hoststream.TalkbackServer
	sourceID string
	playback *http.Server
}

type spotlightBackend struct {
	p   *plugin
	id  string
	iid int
}

func (b spotlightBackend) SetAndRead(ctx context.Context, on bool) (bool, error) {
	var actual bool
	err := b.p.withAccount(ctx, func(client *wyzeauth.Client, t wyzeauth.Tokens) error {
		var e error
		actual, e = client.SetOGSpotlight(ctx, t.Access, b.id, b.iid, on)
		return e
	})
	return actual, err
}

type sirenBackend struct {
	p   *plugin
	id  string
	iid int
}

func (b sirenBackend) SetAndRead(ctx context.Context, on bool) (bool, error) {
	var actual bool
	err := b.p.withAccount(ctx, func(client *wyzeauth.Client, t wyzeauth.Tokens) error {
		var err error
		actual, err = client.SetOGSiren(ctx, t.Access, b.id, b.iid, on)
		return err
	})
	return actual, err
}

func (s *cameraSource) StreamUrl(id string) (string, error) {
	if id != s.sourceID {
		return "", errors.New("unsupported Wyze OG source")
	}
	return s.source.URL(), nil
}

func (s *cameraSource) TalkUrl(id string) (string, error) {
	if id != s.sourceID || s.talk == nil {
		return "", errors.New("unsupported Wyze OG talkback source")
	}
	return s.talk.URL(), nil
}

var (
	_ cui.StreamingInterface = (*cameraSource)(nil)
	_ cui.TalkbackInterface  = (*cameraSource)(nil)
)

type plugin struct {
	cui.BasePlugin
	mu                    sync.Mutex
	accountMu             sync.Mutex
	cameras               map[string]*cui.CameraDevice
	sources               map[string]*cameraSource
	ready                 bool
	devices               []wyzeauth.Device
	deviceAt, deviceRetry time.Time
}

func newPlugin(logger *cui.Logger, api *cui.PluginAPI, storage *cui.DeviceStorage) cui.Plugin {
	p := &plugin{BasePlugin: cui.NewBasePlugin(logger, api, storage), cameras: map[string]*cui.CameraDevice{}, sources: map[string]*cameraSource{}}
	api.On(string(cui.APIEventFinishLaunching), func(...any) { p.start() })
	api.On(string(cui.APIEventShutdown), func(...any) { p.stop() })
	return p
}
func (p *plugin) ConfigureCameras(cameras []*cui.CameraDevice) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, c := range cameras {
		p.cameras[c.ID()] = c
	}
	return nil
}
func (p *plugin) start() {
	p.mu.Lock()
	p.ready = true
	cameras := make([]*cui.CameraDevice, 0, len(p.cameras))
	for _, c := range p.cameras {
		cameras = append(cameras, c)
	}
	p.mu.Unlock()
	for _, c := range cameras {
		if err := p.attach(c); err != nil {
			p.Logger.Warn("Wyze OG initialization failed:", err)
		}
	}
}
func (p *plugin) stop() {
	p.mu.Lock()
	p.ready = false
	for _, s := range p.sources {
		s.source.Close()
		if s.talk != nil {
			s.talk.Close()
			if s.playback != nil {
				_ = s.playback.Close()
			}
		}
	}
	p.sources = map[string]*cameraSource{}
	p.mu.Unlock()
}
func (p *plugin) OnCameraAdded(c *cui.CameraDevice) error {
	p.mu.Lock()
	p.cameras[c.ID()] = c
	ready := p.ready
	p.mu.Unlock()
	if ready {
		return p.attach(c)
	}
	return nil
}
func (p *plugin) OnCameraReleased(id string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if s := p.sources[id]; s != nil {
		s.source.Close()
		if s.talk != nil {
			s.talk.Close()
			if s.playback != nil {
				_ = s.playback.Close()
			}
		}
		delete(p.sources, id)
	}
	delete(p.cameras, id)
	return nil
}
func (p *plugin) attach(c *cui.CameraDevice) error {
	id := c.NativeID()
	m, err := p.addresses()
	if err != nil {
		return err
	}
	ip := m[id]
	if !strings.HasPrefix(id, "GW_GC1_") || !validIP(ip) {
		return errors.New("missing OG identity or private LAN address")
	}
	hd := c.HighResolutionSource()
	if hd == nil {
		return errors.New("missing HD source")
	}
	p.mu.Lock()
	if !p.ready || p.cameras[c.ID()] != c || p.sources[c.ID()] != nil {
		p.mu.Unlock()
		return nil
	}
	for otherID, other := range p.cameras {
		if otherID != c.ID() && other.NativeID() == id && p.sources[otherID] != nil {
			p.mu.Unlock()
			return errors.New("duplicate OG camera")
		}
	}
	var grant wyzeauth.GwellCredentials
	var issued time.Time
	tbSession := talkback.NewSession()
	talkSrv, err := hoststream.NewTalkbackServer(hoststream.TalkbackHooks{
		Open:       func(ctx context.Context) error { return tbSession.SetOpen(ctx, true) },
		SendAudio:  tbSession.SendAudio,
		CloseAudio: func(ctx context.Context) error { return tbSession.SetOpen(ctx, false) },
		Report:     func(message string) { p.Logger.Warn(message) },
	})
	if err != nil {
		p.mu.Unlock()
		return err
	}
	src, err := hoststream.NewAVWithTalkback(func(ctx context.Context, w io.Writer) error {
		if grant.AccessToken == "" || time.Since(issued) > 10*time.Minute {
			authCtx, cancel := context.WithTimeout(ctx, 50*time.Second)
			err := p.withAccount(authCtx, func(client *wyzeauth.Client, t wyzeauth.Tokens) error {
				ds, e := client.Devices(authCtx, t.Access)
				if e != nil {
					return e
				}
				count := 0
				for _, d := range ds {
					if d.ID == id && og(d) {
						count++
					}
				}
				if count != 1 {
					return errors.New("OG identity no longer verified")
				}
				grant, e = client.Register(authCtx, t.Access, id)
				if e == nil {
					issued = time.Now()
				}
				return e
			})
			cancel()
			if err != nil {
				return err
			}
		}
		return gwellbridge.RunAttempt(ctx, gwellbridge.Config{
			KeepAVHeader: true,
			DeviceID:     id,
			LANIP:        ip,
			AccessID:     grant.AccessID,
			AccessToken:  grant.AccessToken,
			ViewerAV:     tbSession.Outbound(),
			ViewerReply:  tbSession.Receive,
		}, w)
	}, func(message string) { p.Logger.Warn(message) }, talkSrv)
	if err != nil {
		p.mu.Unlock()
		talkSrv.Close()
		return err
	}
	s := &cameraSource{source: src, talk: talkSrv, sourceID: hd.ID()}
	p.sources[c.ID()] = s
	p.mu.Unlock()
	if err = c.Implement(s); err != nil {
		p.mu.Lock()
		if p.sources[c.ID()] == s {
			delete(p.sources, c.ID())
		}
		p.mu.Unlock()
		src.Close()
		talkSrv.Close()
		return err
	}
	p.mu.Lock()
	active := p.ready && p.sources[c.ID()] == s
	p.mu.Unlock()
	if !active {
		return errors.New("camera released during initialization")
	}
	if err = c.Connect(); err != nil {
		return err
	}
	config, configErr := p.speakerSettings(id)
	if configErr != nil {
		p.Logger.Warn("OG speaker settings unavailable:", configErr)
	}
	if configErr == nil && config.Bind != "" {
		server, err := talkSrv.ServePlayback(config.Bind, config.Token, config.Cert, config.Key)
		if err != nil {
			p.Logger.Warn("OG speaker endpoint unavailable:", err)
		} else {
			p.mu.Lock()
			if p.sources[c.ID()] == s {
				s.playback = server
			} else {
				_ = server.Close()
			}
			p.mu.Unlock()
		}
	}

	var state wyzeauth.OGStates
	probeCtx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	err = p.withAccount(probeCtx, func(client *wyzeauth.Client, t wyzeauth.Tokens) error {
		var e error
		state, e = client.OGStates(probeCtx, t.Access, id)
		return e
	})
	cancel()
	if err == nil && (state.Siren != nil || state.HasSiren) {
		active := state.Siren != nil && *state.Siren
		if sirenErr := p.registerSiren(c, id, state.SirenIID, active); sirenErr != nil {
			p.Logger.Warn("OG siren registration failed:", sirenErr)
		}
	}
	if err != nil || state.Spotlight == nil {
		if err != nil {
			p.Logger.Warn("OG spotlight discovery unavailable:", err)
		} else {
			p.Logger.Warn("OG spotlight property absent")
		}
		return nil
	}
	light, err := entities.NewSpotlight(id, spotlightBackend{p: p, id: id, iid: state.SpotlightIID})
	if err != nil {
		return err
	}
	if err = c.AddSensor(light); err != nil {
		return err
	}
	if *state.Spotlight {
		return light.LightControl.SetOn()
	}
	return light.LightControl.SetOff()
}
func (p *plugin) registerSiren(c *cui.CameraDevice, id string, iid int, active bool) error {
	siren, err := entities.NewSiren(id, sirenBackend{p: p, id: id, iid: iid})
	if err != nil {
		return err
	}
	if err = c.AddSensor(siren); err != nil {
		return err
	}
	if active {
		return siren.SirenControl.SetActive()
	}
	return siren.SirenControl.SetInactive()
}
func main() {
	// Inherited Gwell logs can contain session material. SDK logging is separate.
	log.SetOutput(io.Discard)
	cui.Run(newPlugin)
}
