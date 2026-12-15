import { readFileSync } from 'node:fs';
const pkg = JSON.parse(readFileSync('package.json','utf8'));
const evidence = JSON.parse(readFileSync('docs/release-evidence.json','utf8'));
const required = ['upstreamLicense','lockedDependencies','hostSdk','gwellFraming','hostGo2rtc','restartRecovery','localMediaAudit','homekitAndMqtt','hardwareControls','talkAndTts','packageInstallRollback'];
if (!/^0\.1\.0-beta\.\d+$/.test(pkg.version)) throw new Error('Expected an explicit 0.1.0 beta version');
for (const key of required) {
 const gate = evidence[key];
 if (gate?.passed !== true || typeof gate?.evidence !== 'string' || !gate.evidence.trim()) {
  throw new Error('Release blocked: '+key+' lacks verified evidence');
 }
}
console.log('Release evidence gates satisfied; CI validation still required.');
