import type { CameraUiBuildOptions } from '@camera.ui/cli';
const config: CameraUiBuildOptions = {
  language: 'go',
  input: ['src/main.go', 'src/account.go'],
  mode: 'production',
  go: {
    cgoEnabled: '0',
    targets: [
      { goos: 'darwin', goarch: 'arm64' },
      { goos: 'darwin', goarch: 'amd64' },
      { goos: 'windows', goarch: 'amd64' },
    ],
  },
};
export default config;
