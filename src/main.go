package main

import (
 "errors"

 cui "github.com/cameraui/sdk/go"
)

type plugin struct { cui.BasePlugin }

func newPlugin(logger *cui.Logger, api *cui.PluginAPI, storage *cui.DeviceStorage) cui.Plugin {
 return &plugin{BasePlugin: cui.NewBasePlugin(logger, api, storage)}
}

var errTransportPending = errors.New("Wyze OG: Gwell transport is not implemented yet")

func (p *plugin) ConfigureCameras(cameras []*cui.CameraDevice) error {
 if len(cameras) != 0 { return errTransportPending }
 return nil
}

func (p *plugin) OnCameraAdded(_ *cui.CameraDevice) error { return errTransportPending }
func (p *plugin) OnCameraReleased(_ string) error { return nil }

func main() { cui.Run(newPlugin) }
