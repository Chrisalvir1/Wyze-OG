import { PluginInterface, PluginRole, SensorType } from '@camera.ui/sdk';
import type { PluginContract } from '@camera.ui/sdk';

export const contract: PluginContract = {
  name: 'Wyze OG',
  role: PluginRole.CameraController,
  provides: [SensorType.Light, SensorType.Siren],
  consumes: [],
  interfaces: [PluginInterface.DiscoveryProvider],
};
export default contract;
