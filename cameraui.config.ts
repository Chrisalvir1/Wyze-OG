import type { CameraUiBuildOptions } from '@camera.ui/cli';

// The first beta targets the hardware already tested. Intel is deferred.
const config: CameraUiBuildOptions = {
  language: 'go',
  input: ['src/main.go'],
  mode: 'production',
  go: {
    cgoEnabled: '0',
    targets: [{ goos: 'darwin', goarch: 'arm64' }],
  },
};
export default config;
