import { PluginRole } from '@camera.ui/sdk';
import type { PluginContract } from '@camera.ui/sdk';

// No sensor capabilities are advertised before they are implemented and verified.
export const contract: PluginContract = {
  name: 'Wyze OG',
  role: PluginRole.CameraController,
  provides: [],
  consumes: [],
  interfaces: [],
};
export default contract;
